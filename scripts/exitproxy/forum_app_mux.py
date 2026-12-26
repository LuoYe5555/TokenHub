# -*- coding: utf-8 -*-
"""YG 小站论坛 — Flask + SQLite 轻量论坛
功能: 注册/登录、头像上传、发帖回帖、附件上传、板块管理、用户权限管理
部署: python3 app.py (监听 0.0.0.0:19162)
"""
import os
import io
import sqlite3
import secrets
import hashlib
import hmac
import time
from datetime import datetime, timedelta
from PIL import Image
from flask import (Flask, request, session, redirect, url_for, render_template,
                   flash, send_from_directory, abort, g)

BASE = os.path.dirname(os.path.abspath(__file__))
DB_PATH = os.path.join(BASE, 'forum.db')
UPLOAD_DIR = os.path.join(BASE, 'uploads')
AVATAR_DIR = os.path.join(UPLOAD_DIR, 'avatars')
FILE_DIR = os.path.join(UPLOAD_DIR, 'files')
for d in (UPLOAD_DIR, AVATAR_DIR, FILE_DIR):
    os.makedirs(d, exist_ok=True)

MAX_AVATAR = 2 * 1024 * 1024      # 2MB
MAX_FILE = 10 * 1024 * 1024       # 10MB
ALLOWED_FILE_EXT = {'.jpg', '.jpeg', '.png', '.gif', '.webp', '.zip', '.rar',
                    '.7z', '.txt', '.pdf', '.mp3', '.mp4', '.map', '.cfg', '.bsp',
                    '.bin', '.apk', '.ipa', '.exe', '.msi', '.dmg', '.iso', '.tar',
                    '.gz', '.tgz', '.bz2', '.xz', '.md', '.doc', '.docx', '.xls',
                    '.xlsx', '.ppt', '.pptx', '.flv', '.mkv', '.avi', '.wav', '.log',
                    '.json', '.xml', '.csv', '.sql', '.py', '.js', '.sh', '.bat',
                    '.dll', '.so', '.pak', '.vpk', '.gma', '.sav', '.fob', '.rpf'}

app = Flask(__name__)
app.secret_key = secrets.token_hex(32)
app.config['MAX_CONTENT_LENGTH'] = 1024 * 1024 * 1024  # 全局上限 1G, 逐用户在 save_attachment 里控制

# /tmp 是 100M tmpfs — 大文件上传必须走 /home/container 磁盘, 否则 Errno 28
TMP_DIR = '/home/container/tmp uploads'
os.environ['TMPDIR'] = '/home/container/tmpup'
os.makedirs('/home/container/tmpup', exist_ok=True)
import tempfile as _tempfile
_tempfile.tempdir = '/home/container/tmpup'

# ---------------------------------------------------------------- DB
def db():
    if 'db' not in g:
        g.db = sqlite3.connect(DB_PATH, timeout=15)
        g.db.row_factory = sqlite3.Row
        g.db.execute('PRAGMA foreign_keys=ON')
        g.db.execute('PRAGMA busy_timeout=15000')
        try:
            g.db.execute('PRAGMA journal_mode=WAL')
        except Exception:
            pass
    return g.db

@app.teardown_appcontext
def close_db(exc):
    d = g.pop('db', None)
    if d is not None:
        try:
            if exc is None:
                d.commit()   # 请求正常结束时提交未显式 commit 的变更, 防止读连接持锁
            else:
                d.rollback()
        except Exception:
            pass
        d.close()

def hash_pw(pw, salt=None):
    if salt is None:
        salt = secrets.token_hex(16)
    h = hashlib.pbkdf2_hmac('sha256', pw.encode(), bytes.fromhex(salt), 200_000).hex()
    return salt, h

def verify_pw(pw, salt, expect):
    _, h = hash_pw(pw, salt)
    return hmac.compare_digest(h, expect)

SCHEMA = '''
CREATE TABLE IF NOT EXISTS users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    username TEXT UNIQUE NOT NULL,
    pw_salt TEXT NOT NULL,
    pw_hash TEXT NOT NULL,
    avatar TEXT DEFAULT '',
    role TEXT NOT NULL DEFAULT 'member',   -- admin / moderator / member / banned
    created_at TEXT NOT NULL,
    bio TEXT DEFAULT ''
);CREATE TABLE IF NOT EXISTS boards (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT UNIQUE NOT NULL,
    description TEXT DEFAULT '',
    sort INTEGER DEFAULT 0,
    created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS topics (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    board_id INTEGER NOT NULL REFERENCES boards(id) ON DELETE CASCADE,
    user_id INTEGER NOT NULL REFERENCES users(id),
    title TEXT NOT NULL,
    body TEXT NOT NULL,
    pinned INTEGER DEFAULT 0,
    locked INTEGER DEFAULT 0,
    views INTEGER DEFAULT 0,
    created_at TEXT NOT NULL,
    last_reply_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS replies (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    topic_id INTEGER NOT NULL REFERENCES topics(id) ON DELETE CASCADE,
    user_id INTEGER NOT NULL REFERENCES users(id),
    body TEXT NOT NULL,
    created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS attachments (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    topic_id INTEGER,
    reply_id INTEGER,
    user_id INTEGER NOT NULL,
    fname TEXT NOT NULL,
    stored TEXT NOT NULL,
    size INTEGER NOT NULL,
    created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS drafts (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title TEXT DEFAULT '',
    body TEXT DEFAULT '',
    created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS draft_files (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    draft_id INTEGER NOT NULL REFERENCES drafts(id) ON DELETE CASCADE,
    user_id INTEGER NOT NULL,
    fname TEXT NOT NULL,
    stored TEXT NOT NULL,
    size INTEGER NOT NULL,
    created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS chat_msgs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    body TEXT DEFAULT '',
    fname TEXT DEFAULT '',
    stored TEXT DEFAULT '',
    size INTEGER DEFAULT 0,
    is_voice INTEGER DEFAULT 0,
    duration INTEGER DEFAULT 0,
    created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS temp_rooms (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    token TEXT UNIQUE NOT NULL,
    name TEXT NOT NULL,
    owner_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    expires_at TEXT NOT NULL,
    created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS temp_room_members (
    room_id INTEGER NOT NULL REFERENCES temp_rooms(id) ON DELETE CASCADE,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    joined_at TEXT NOT NULL,
    UNIQUE(room_id, user_id)
);
CREATE TABLE IF NOT EXISTS temp_msgs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    room_id INTEGER NOT NULL REFERENCES temp_rooms(id) ON DELETE CASCADE,
    user_id INTEGER NOT NULL,
    body TEXT DEFAULT '',
    fname TEXT DEFAULT '',
    stored TEXT DEFAULT '',
    size INTEGER DEFAULT 0,
    is_voice INTEGER DEFAULT 0,
    duration INTEGER DEFAULT 0,
    created_at TEXT NOT NULL
);
'''

def init_db():
    d = sqlite3.connect(DB_PATH)
    d.executescript(SCHEMA)
    # 轻量迁移: 旧库补列
    cols = {r[1] for r in d.execute('PRAGMA table_info(topics)').fetchall()}
    if 'edited_at' not in cols:
        d.execute('ALTER TABLE topics ADD COLUMN edited_at TEXT DEFAULT ""')
    cols = {r[1] for r in d.execute('PRAGMA table_info(replies)').fetchall()}
    if 'edited_at' not in cols:
        d.execute('ALTER TABLE replies ADD COLUMN edited_at TEXT DEFAULT ""')
    now = datetime.now().strftime('%Y-%m-%d %H:%M:%S')
    # 默认板块: 公告
    d.execute("INSERT OR IGNORE INTO boards (name, description, sort, created_at) VALUES ('公告', '站点公告与重要通知', 0, ?)", (now,))
    d.commit()
    d.close()

init_db()

# ---------------------------------------------------------------- helpers
ROLE_RANK = {'banned': 0, 'member': 0, 'moderator': 1, 'admin': 2}

def current_user():
    uid = session.get('uid')
    if not uid:
        return None
    return db().execute('SELECT * FROM users WHERE id=?', (uid,)).fetchone()

app.jinja_env.globals['current_user'] = current_user
app.jinja_env.globals['ROLE_RANK'] = ROLE_RANK

def all_boards():
    d = db()
    rows = d.execute('''SELECT b.id, b.name,
                        (SELECT COUNT(*) FROM topics t WHERE t.board_id=b.id) count
                        FROM boards b ORDER BY b.sort, b.id''').fetchall()
    return rows

app.jinja_env.globals['all_boards'] = all_boards

def require_login():
    u = current_user()
    if not u:
        flash('请先登录', 'error')
        redirect(url_for('login'))
    return u

def require_role(min_role):
    u = current_user()
    if not u or ROLE_RANK.get(u['role'], -1) < ROLE_RANK[min_role]:
        abort(403)
    return u

def safe_name(name):
    return ''.join(c for c in name if c not in '\\/:*?"<>|')[:80] or 'file'

def save_avatar(file):
    data = file.read()
    if len(data) > MAX_AVATAR:
        raise ValueError('头像超过 2MB')
    img = Image.open(io.BytesIO(data)).convert('RGB')
    img.thumbnail((256, 256))
    fname = f'{int(time.time()*1000)}_{secrets.token_hex(4)}.png'
    img.save(os.path.join(AVATAR_DIR, fname), 'PNG')
    return fname

def save_attachment(file, user_role='member'):
    orig = safe_name(file.filename)
    ext = os.path.splitext(orig)[1].lower()
    if ext not in ALLOWED_FILE_EXT:
        raise ValueError(f'不支持的文件类型 {ext}')
    # 管理员/版主不受大小限制, 普通用户 10MB
    if ROLE_RANK.get(user_role, 0) >= ROLE_RANK['moderator']:
        limit = None
    else:
        limit = MAX_FILE
    data = file.read()
    if limit and len(data) > limit:
        raise ValueError('附件超过 10MB')
    stored = f'{int(time.time()*1000)}_{secrets.token_hex(6)}{ext}'
    with open(os.path.join(FILE_DIR, stored), 'wb') as f:
        f.write(data)
    return orig, stored, len(data)

def attachments_for(topic_id=None, reply_id=None):
    d = db()
    if topic_id:
        return d.execute('SELECT * FROM attachments WHERE topic_id=?', (topic_id,)).fetchall()
    return d.execute('SELECT * FROM attachments WHERE reply_id=?', (reply_id,)).fetchall()

app.jinja_env.globals['attachments_for'] = attachments_for

def parse_render(body):
    """极简安全排版: 换行转 <br>，[url][/url] 转链接，[img][/img] 转图片，转义其余 HTML"""
    from markupsafe import escape
    import re
    text = str(escape(body))
    text = re.sub(r'\[img\](https?://[^\s<]+\.(?:png|jpg|jpeg|gif|webp))\[/img\]',
                  r'<img src="\1" style="max-width:100%">', text, flags=re.I)
    text = re.sub(r'\[url\](https?://[^\s<]+)\[/url\]',
                  r'<a href="\1" target="_blank" rel="noopener">\1</a>', text, flags=re.I)
    return text.replace('\r\n', '<br>').replace('\n', '<br>')

app.jinja_env.globals['render_body'] = parse_render

# ---------------------------------------------------------------- routes
@app.route('/')
def index():
    d = db()
    boards = d.execute('SELECT * FROM boards ORDER BY sort, id').fetchall()
    stats = {}
    for b in boards:
        row = d.execute('''SELECT COUNT(*) c, MAX(COALESCE(r.created_at, t.created_at)) last
                           FROM topics t LEFT JOIN replies r ON r.topic_id=t.id
                           WHERE t.board_id=?''', (b['id'],)).fetchone()
        stats[b['id']] = dict(row)
    recent = d.execute('''SELECT t.*, u.username, b.name bname,
                          (SELECT COUNT(*) FROM replies WHERE topic_id=t.id) rc
                          FROM topics t
                          JOIN users u ON u.id=t.user_id JOIN boards b ON b.id=t.board_id
                          ORDER BY t.last_reply_at DESC LIMIT 8''').fetchall()
    return render_template('index.html', boards=boards, stats=stats, recent=recent)

# ---------------------------------------------------------------- search
@app.route('/search')
def search():
    q = request.args.get('q', '').strip()
    scope = request.args.get('scope', 'all')   # all / title / body / author
    page = max(1, request.args.get('page', 1, type=int))
    per = 15
    results = []
    total = 0
    reply_hits = []
    if q:
        like = f'%{q}%'
        d = db()
        if scope == 'all':
            # 全文: 标题/正文命中 OR 主题下有回复命中
            cond = '(t.title LIKE ? OR t.body LIKE ? OR EXISTS(SELECT 1 FROM replies r3 WHERE r3.topic_id=t.id AND r3.body LIKE ?))'
            params = (like, like, like)
        elif scope == 'title':
            cond = 't.title LIKE ?'
            params = (like,)
        elif scope == 'body':
            cond = '(t.body LIKE ? OR EXISTS(SELECT 1 FROM replies r3 WHERE r3.topic_id=t.id AND r3.body LIKE ?))'
            params = (like, like)
        elif scope == 'author':
            cond = 'u.username LIKE ?'
            params = (like,)
        else:
            cond = '(t.title LIKE ? OR t.body LIKE ? OR EXISTS(SELECT 1 FROM replies r3 WHERE r3.topic_id=t.id AND r3.body LIKE ?))'
            params = (like, like, like)
        base_where = f'WHERE {cond}'
        # 帖子搜索 (含置顶排序)
        total = d.execute(f'''SELECT COUNT(*) c FROM topics t JOIN users u ON u.id=t.user_id
                              {base_where}''', params).fetchone()['c']
        results = d.execute(f'''SELECT t.*, u.username, b.name bname,
                                (SELECT COUNT(*) FROM replies WHERE topic_id=t.id) rc,
                                (SELECT COUNT(*) FROM replies r2 WHERE r2.topic_id=t.id AND r2.body LIKE ?) rmatches
                                FROM topics t
                                JOIN users u ON u.id=t.user_id JOIN boards b ON b.id=t.board_id
                                {base_where}
                                ORDER BY t.pinned DESC, t.last_reply_at DESC
                                LIMIT ? OFFSET ?''', params + (like, per, (page-1)*per)).fetchall()
        # 回复命中 (每个主题最多显示一条, 用于「回复中提到」)
        reply_hits = {t['id']: t['rmatches'] for t in results}
    return render_template('search.html', q=q, scope=scope, results=results,
                           total=total, page=page,
                           pages=max(1, (total+per-1)//per) if q else 1)

@app.route('/b/<int:bid>')
def board(bid):
    d = db()
    b = d.execute('SELECT * FROM boards WHERE id=?', (bid,)).fetchone()
    if not b:
        abort(404)
    page = max(1, request.args.get('page', 1, type=int))
    per = 15
    total = d.execute('SELECT COUNT(*) c FROM topics WHERE board_id=?', (bid,)).fetchone()['c']
    topics = d.execute('''SELECT t.*, u.username, u.avatar,
                          (SELECT COUNT(*) FROM replies WHERE topic_id=t.id) rc
                          FROM topics t JOIN users u ON u.id=t.user_id
                          WHERE t.board_id=?
                          ORDER BY t.pinned DESC, t.last_reply_at DESC
                          LIMIT ? OFFSET ?''', (bid, per, (page-1)*per)).fetchall()
    return render_template('board.html', board=b, topics=topics, page=page,
                           pages=max(1, (total+per-1)//per))

@app.route('/t/<int:tid>', methods=['GET', 'POST'])
def topic(tid):
    d = db()
    t = d.execute('''SELECT t.*, u.username, u.avatar, u.role, b.name bname, b.id bid
                     FROM topics t JOIN users u ON u.id=t.user_id JOIN boards b ON b.id=t.board_id
                     WHERE t.id=?''', (tid,)).fetchone()
    if not t:
        abort(404)
    if request.method == 'POST':
        u = require_login()
        if not u:
            return redirect(url_for('login'))
        if u['role'] == 'banned':
            flash('你已被封禁', 'error')
            return redirect(url_for('topic', tid=tid))
        if t['locked'] and u['role'] != 'admin':
            flash('帖子已锁定', 'error')
            return redirect(url_for('topic', tid=tid))
        body = request.form.get('body', '').strip()
        if not body:
            flash('回复内容为空', 'error')
            return redirect(url_for('topic', tid=tid))
        now = datetime.now().strftime('%Y-%m-%d %H:%M:%S')
        cur = d.execute('INSERT INTO replies (topic_id, user_id, body, created_at) VALUES (?,?,?,?)',
                        (tid, u['id'], body, now))
        rid = cur.lastrowid
        for f in request.files.getlist('files'):
            if f and f.filename:
                try:
                    orig, stored, size = save_attachment(f, u['role'])
                    d.execute('''INSERT INTO attachments (reply_id, user_id, fname, stored, size, created_at)
                                 VALUES (?,?,?,?,?,?)''', (rid, u['id'], orig, stored, size, now))
                except ValueError as e:
                    flash(str(e), 'error')
        d.execute('UPDATE topics SET last_reply_at=? WHERE id=?', (now, tid))
        d.commit()
        return redirect(url_for('topic', tid=tid) + f'#r{rid}')
    d.execute('UPDATE topics SET views=views+1 WHERE id=?', (tid,))
    d.commit()
    replies = d.execute('''SELECT r.*, u.username, u.avatar, u.role FROM replies r
                           JOIN users u ON u.id=r.user_id WHERE r.topic_id=? ORDER BY r.id''', (tid,)).fetchall()
    return render_template('topic.html', t=t, replies=replies)

# ---------------------------------------------------------------- edit topic/reply (own posts; admin/mod any)
@app.route('/edit/topic/<int:tid>', methods=['GET', 'POST'])
def edit_topic(tid):
    u = require_login()
    if not u:
        return redirect(url_for('login'))
    d = db()
    t = d.execute('SELECT * FROM topics WHERE id=?', (tid,)).fetchone()
    if not t:
        abort(404)
    is_owner = t['user_id'] == u['id']
    is_staff = ROLE_RANK[u['role']] >= ROLE_RANK['moderator']
    if not (is_owner or is_staff):
        abort(403)
    if u['role'] == 'banned':
        abort(403)
    if request.method == 'POST':
        title = request.form.get('title', '').strip()
        body = request.form.get('body', '').strip()
        if not title or not body:
            flash('标题和内容不能为空', 'error')
        else:
            d.execute('UPDATE topics SET title=?, body=?, edited_at=? WHERE id=?',
                      (title, body, datetime.now().strftime('%Y-%m-%d %H:%M:%S'), tid))
            # 追加附件 (可多选)
            for f in request.files.getlist('files'):
                if f and f.filename:
                    try:
                        orig, stored, size = save_attachment(f, u['role'])
                        d.execute('''INSERT INTO attachments (topic_id, user_id, fname, stored, size, created_at)
                                     VALUES (?,?,?,?,?,?)''',
                                  (tid, u['id'], orig, stored, size, datetime.now().strftime('%Y-%m-%d %H:%M:%S')))
                    except ValueError as e:
                        flash(str(e), 'error')
            d.commit()
            flash('帖子已更新', 'ok')
            return redirect(url_for('topic', tid=tid))
    atts = d.execute('SELECT * FROM attachments WHERE topic_id=? ORDER BY id', (tid,)).fetchall()
    boards = d.execute('SELECT * FROM boards ORDER BY sort, id').fetchall()
    return render_template('edit_topic.html', t=t, atts=atts, boards=boards)

@app.route('/edit/reply/<int:rid>', methods=['GET', 'POST'])
def edit_reply(rid):
    u = require_login()
    if not u:
        return redirect(url_for('login'))
    d = db()
    r = d.execute('SELECT * FROM replies WHERE id=?', (rid,)).fetchone()
    if not r:
        abort(404)
    is_owner = r['user_id'] == u['id']
    is_staff = ROLE_RANK[u['role']] >= ROLE_RANK['moderator']
    if not (is_owner or is_staff):
        abort(403)
    if u['role'] == 'banned':
        abort(403)
    if request.method == 'POST':
        body = request.form.get('body', '').strip()
        if not body:
            flash('回复内容不能为空', 'error')
        else:
            d.execute('UPDATE replies SET body=?, edited_at=? WHERE id=?',
                      (body, datetime.now().strftime('%Y-%m-%d %H:%M:%S'), rid))
            for f in request.files.getlist('files'):
                if f and f.filename:
                    try:
                        orig, stored, size = save_attachment(f, u['role'])
                        d.execute('''INSERT INTO attachments (reply_id, user_id, fname, stored, size, created_at)
                                     VALUES (?,?,?,?,?,?)''',
                                  (rid, u['id'], orig, stored, size, datetime.now().strftime('%Y-%m-%d %H:%M:%S')))
                    except ValueError as e:
                        flash(str(e), 'error')
            d.commit()
            flash('回复已更新', 'ok')
            return redirect(url_for('topic', tid=r['topic_id']) + f'#r{rid}')
    atts = d.execute('SELECT * FROM attachments WHERE reply_id=? ORDER BY id', (rid,)).fetchall()
    return render_template('edit_reply.html', r=r, atts=atts)

@app.route('/edit/att/del/<int:aid>', methods=['POST'])
def edit_att_del(aid):
    u = require_login()
    d = db()
    a = d.execute('SELECT * FROM attachments WHERE id=?', (aid,)).fetchone()
    if not a:
        abort(404)
    # 权限: 附件上传者本人 / 主题或回复作者 / 版主以上
    owner_id = None
    if a['topic_id']:
        owner_id = d.execute('SELECT user_id FROM topics WHERE id=?', (a['topic_id'],)).fetchone()['user_id']
    elif a['reply_id']:
        owner_id = d.execute('SELECT user_id FROM replies WHERE id=?', (a['reply_id'],)).fetchone()['user_id']
    allowed = (a['user_id'] == u['id']) or (owner_id == u['id']) or (ROLE_RANK[u['role']] >= ROLE_RANK['moderator'])
    if not allowed:
        abort(403)
    p = os.path.join(FILE_DIR, a['stored'])
    if os.path.exists(p):
        os.remove(p)
    d.execute('DELETE FROM attachments WHERE id=?', (aid,))
    d.commit()
    if a['topic_id']:
        return redirect(url_for('edit_topic', tid=a['topic_id']))
    return redirect(url_for('edit_reply', rid=a['reply_id']))

@app.route('/new', methods=['GET', 'POST'])
def new_topic():
    u = require_login()
    if not u:
        return redirect(url_for('login'))
    if u['role'] == 'banned':
        abort(403)
    d = db()
    if request.method == 'POST':
        bid = request.form.get('board', type=int)
        title = request.form.get('title', '').strip()
        body = request.form.get('body', '').strip()
        if not title or not body:
            flash('标题和内容不能为空', 'error')
            return redirect(request.url)
        b = d.execute('SELECT * FROM boards WHERE id=?', (bid,)).fetchone()
        if not b:
            abort(404)
        now = datetime.now().strftime('%Y-%m-%d %H:%M:%S')
        cur = d.execute('''INSERT INTO topics (board_id, user_id, title, body, created_at, last_reply_at)
                           VALUES (?,?,?,?,?,?)''', (bid, u['id'], title, body, now, now))
        tid = cur.lastrowid
        for f in request.files.getlist('files'):
            if f and f.filename:
                try:
                    orig, stored, size = save_attachment(f, u['role'])
                    d.execute('''INSERT INTO attachments (topic_id, user_id, fname, stored, size, created_at)
                                 VALUES (?,?,?,?,?,?)''', (tid, u['id'], orig, stored, size, now))
                except ValueError as e:
                    flash(str(e), 'error')
        d.commit()
        return redirect(url_for('topic', tid=tid))
    boards = d.execute('SELECT * FROM boards ORDER BY sort, id').fetchall()
    return render_template('new.html', boards=boards)

@app.route('/register', methods=['GET', 'POST'])
def register():
    if request.method == 'POST':
        uname = request.form.get('username', '').strip()
        pw = request.form.get('password', '')
        pw2 = request.form.get('password2', '')
        if not (2 <= len(uname) <= 20) or not uname.isalnum() and not all(c.isalnum() or c in '_-' for c in uname):
            flash('用户名 2-20 位，仅字母数字下划线连字符', 'error')
        elif len(pw) < 6:
            flash('密码至少 6 位', 'error')
        elif pw != pw2:
            flash('两次密码不一致', 'error')
        else:
            d = db()
            if d.execute('SELECT 1 FROM users WHERE username=?', (uname,)).fetchone():
                flash('用户名已存在', 'error')
            else:
                salt, h = hash_pw(pw)
                now = datetime.now().strftime('%Y-%m-%d %H:%M:%S')
                d.execute('''INSERT INTO users (username, pw_salt, pw_hash, role, created_at)
                             VALUES (?,?,?,?,?)''', (uname, salt, h, 'member', now))
                d.commit()
                uid = d.execute('SELECT id FROM users WHERE username=?', (uname,)).fetchone()['id']
                session['uid'] = uid
                flash(f'注册成功，欢迎 {uname}！', 'ok')
                return redirect(url_for('index'))
    return render_template('register.html')

@app.route('/login', methods=['GET', 'POST'])
def login():
    if request.method == 'POST':
        uname = request.form.get('username', '').strip()
        pw = request.form.get('password', '')
        u = db().execute('SELECT * FROM users WHERE username=?', (uname,)).fetchone()
        if u and verify_pw(pw, u['pw_salt'], u['pw_hash']):
            if u['role'] == 'banned':
                flash('该账号已被封禁', 'error')
                return render_template('login.html')
            session['uid'] = u['id']
            flash(f'欢迎回来，{uname}', 'ok')
            return redirect(url_for('index'))
        flash('用户名或密码错误', 'error')
    return render_template('login.html')

@app.route('/logout')
def logout():
    session.clear()
    return redirect(url_for('index'))

# 注销账号: 删除账号本身, 但发帖/回帖/上传保留, 挂到「已注销用户」名下
GHOST_USER = '已注销用户'

def get_ghost_id():
    d = db()
    row = d.execute('SELECT id FROM users WHERE username=?', (GHOST_USER,)).fetchone()
    if row:
        return row['id']
    salt, h = hash_pw(secrets.token_hex(32))  # 不可登录的随机密码
    now = datetime.now().strftime('%Y-%m-%d %H:%M:%S')
    d.execute('''INSERT INTO users (username, pw_salt, pw_hash, role, created_at, bio)
                 VALUES (?,?,?,?,?,?)''', (GHOST_USER, salt, h, 'banned', now, '此账号已由用户主动注销'))
    d.commit()
    return d.execute('SELECT id FROM users WHERE username=?', (GHOST_USER,)).fetchone()['id']

@app.route('/deactivate', methods=['POST'])
def deactivate():
    u = require_login()
    if not u:
        return redirect(url_for('login'))
    if u['username'] == GHOST_USER:
        return redirect(url_for('me'))
    confirm = request.form.get('confirm', '')
    if confirm != u['username']:
        flash('请输入你的用户名以确认注销', 'error')
        return redirect(url_for('me'))
    d = db()
    uid = u['id']
    # 头像文件删除
    if u['avatar']:
        p = os.path.join(AVATAR_DIR, u['avatar'])
        if os.path.exists(p):
            os.remove(p)
    ghost_id = get_ghost_id()
    # 内容迁移到幽灵账号 (帖子/回复/附件保留, 归属变更)
    d.execute('UPDATE topics SET user_id=? WHERE user_id=?', (ghost_id, uid))
    d.execute('UPDATE replies SET user_id=? WHERE user_id=?', (ghost_id, uid))
    d.execute('UPDATE attachments SET user_id=? WHERE user_id=?', (ghost_id, uid))
    # 草稿及草稿附件属于私人数据, 一并销毁
    storeds = [r['stored'] for r in d.execute('SELECT stored FROM draft_files WHERE user_id=?', (uid,)).fetchall()]
    for s_ in storeds:
        p = os.path.join(FILE_DIR, s_)
        if os.path.exists(p):
            os.remove(p)
    d.execute('DELETE FROM draft_files WHERE user_id=?', (uid,))
    d.execute('DELETE FROM drafts WHERE user_id=?', (uid,))
    d.execute('DELETE FROM users WHERE id=?', (uid,))
    d.commit()
    session.clear()
    flash('账号已注销。你的帖子与回复已保留（显示为「已注销用户」）。', 'ok')
    return redirect(url_for('index'))

@app.route('/me', methods=['GET', 'POST'])
def me():
    u = require_login()
    if not u:
        return redirect(url_for('login'))
    d = db()
    if request.method == 'POST':
        if 'avatar' in request.files and request.files['avatar'].filename:
            try:
                fname = save_avatar(request.files['avatar'])
                if u['avatar']:
                    old = os.path.join(AVATAR_DIR, u['avatar'])
                    if os.path.exists(old):
                        os.remove(old)
                d.execute('UPDATE users SET avatar=? WHERE id=?', (fname, u['id']))
            except ValueError as e:
                flash(str(e), 'error')
            except Exception:
                flash('头像文件无法识别为图片', 'error')
        bio = request.form.get('bio', '').strip()[:200]
        d.execute('UPDATE users SET bio=? WHERE id=?', (bio, u['id']))
        # 修改密码
        oldpw = request.form.get('oldpw', '')
        newpw = request.form.get('newpw', '')
        if oldpw and newpw:
            if not verify_pw(oldpw, u['pw_salt'], u['pw_hash']):
                flash('旧密码错误', 'error')
            elif len(newpw) < 6:
                flash('新密码至少 6 位', 'error')
            else:
                salt, h = hash_pw(newpw)
                d.execute('UPDATE users SET pw_salt=?, pw_hash=? WHERE id=?', (salt, h, u['id']))
                flash('密码已修改', 'ok')
        d.commit()
        return redirect(url_for('me'))
    mytopics = d.execute('''SELECT t.*, b.name bname, (SELECT COUNT(*) FROM replies WHERE topic_id=t.id) rc
                            FROM topics t JOIN boards b ON b.id=t.board_id
                            WHERE t.user_id=? ORDER BY t.created_at DESC LIMIT 20''', (u['id'],)).fetchall()
    return render_template('me.html', mytopics=mytopics)

@app.route('/u/<username>')
def profile(username):
    d = db()
    u = d.execute('SELECT * FROM users WHERE username=?', (username,)).fetchone()
    if not u:
        abort(404)
    topics = d.execute('''SELECT t.*, b.name bname, (SELECT COUNT(*) FROM replies WHERE topic_id=t.id) rc
                          FROM topics t JOIN boards b ON b.id=t.board_id
                          WHERE t.user_id=? ORDER BY t.created_at DESC LIMIT 30''', (u['id'],)).fetchall()
    replies = d.execute('''SELECT r.*, t.title ttitle, t.id tid FROM replies r
                           JOIN topics t ON t.id=r.topic_id
                           WHERE r.user_id=? ORDER BY r.created_at DESC LIMIT 30''', (u['id'],)).fetchall()
    return render_template('profile.html', pu=u, topics=topics, replies=replies)

# ---------------------------------------------------------------- admin
@app.route('/admin')
def admin():
    require_role('admin')
    d = db()
    boards = d.execute('SELECT * FROM boards ORDER BY sort, id').fetchall()
    users = d.execute('SELECT * FROM users ORDER BY id').fetchall()
    return render_template('admin.html', boards=boards, users=users)

@app.route('/admin/board', methods=['POST'])
def admin_board():
    require_role('admin')
    d = db()
    act = request.form.get('act')
    now = datetime.now().strftime('%Y-%m-%d %H:%M:%S')
    if act == 'create':
        name = request.form.get('name', '').strip()[:30]
        desc = request.form.get('description', '').strip()[:100]
        if name:
            try:
                d.execute('INSERT INTO boards (name, description, sort, created_at) VALUES (?,?,?,?)',
                          (name, desc, request.form.get('sort', 0, type=int), now))
                flash(f'板块「{name}」已创建', 'ok')
            except sqlite3.IntegrityError:
                flash('板块名已存在', 'error')
    elif act == 'rename':
        bid = request.form.get('id', type=int)
        name = request.form.get('name', '').strip()[:30]
        desc = request.form.get('description', '').strip()[:100]
        if bid and name:
            d.execute('UPDATE boards SET name=?, description=?, sort=? WHERE id=?',
                      (name, desc, request.form.get('sort', 0, type=int), bid))
            flash('板块已更新', 'ok')
    elif act == 'delete':
        bid = request.form.get('id', type=int)
        d.execute('DELETE FROM boards WHERE id=?', (bid,))
        flash('板块及其中帖子已删除', 'ok')
    d.commit()
    return redirect(url_for('admin'))

@app.route('/admin/user', methods=['POST'])
def admin_user():
    require_role('admin')
    d = db()
    uid = request.form.get('id', type=int)
    act = request.form.get('act')
    me = current_user()
    if act == 'role':
        role = request.form.get('role')
        if role in ROLE_RANK and uid:
            if uid == me['id'] and role != 'admin':
                flash('不能降级自己', 'error')
            else:
                d.execute('UPDATE users SET role=? WHERE id=?', (role, uid))
                flash('权限已更新', 'ok')
    elif act == 'resetpw':
        newpw = request.form.get('newpw', '')
        if len(newpw) >= 6:
            salt, h = hash_pw(newpw)
            d.execute('UPDATE users SET pw_salt=?, pw_hash=? WHERE id=?', (salt, h, uid))
            flash('密码已重置', 'ok')
        else:
            flash('新密码至少 6 位', 'error')
    d.commit()
    return redirect(url_for('admin'))

@app.route('/admin/user/delete', methods=['POST'])
def admin_user_delete():
    me = require_role('admin')
    d = db()
    uid = request.form.get('id', type=int)
    target = d.execute('SELECT * FROM users WHERE id=?', (uid,)).fetchone()
    if not target:
        abort(404)
    if uid == me['id']:
        flash('不能删除自己', 'error')
        return redirect(url_for('admin'))
    # 删除头像文件
    if target['avatar']:
        p = os.path.join(AVATAR_DIR, target['avatar'])
        if os.path.exists(p):
            os.remove(p)
    # 删除该用户上传的所有附件物理文件 (帖子附件 + 草稿附件)
    storeds = [r['stored'] for r in d.execute('SELECT stored FROM attachments WHERE user_id=?', (uid,)).fetchall()]
    storeds += [r['stored'] for r in d.execute('SELECT stored FROM draft_files WHERE user_id=?', (uid,)).fetchall()]
    for s_ in set(storeds):
        p = os.path.join(FILE_DIR, s_)
        if os.path.exists(p):
            os.remove(p)
    # 级联清理: 先删该用户的回复 (FK 无 CASCADE), 他的主题会级联带走其回复
    d.execute('DELETE FROM replies WHERE user_id=?', (uid,))
    # 该用户发帖的附件记录 (topic 删除时 attachments 无 FK CASCADE, 手动清)
    d.execute('DELETE FROM attachments WHERE user_id=?', (uid,))
    d.execute('DELETE FROM topics WHERE user_id=?', (uid,))
    d.execute('DELETE FROM draft_files WHERE user_id=?', (uid,))
    d.execute('DELETE FROM drafts WHERE user_id=?', (uid,))
    d.execute('DELETE FROM users WHERE id=?', (uid,))
    d.commit()
    flash(f'用户 {target["username"]} 已删除', 'ok')
    return redirect(url_for('admin'))

# ---------------------------------------------------------------- moderation
@app.route('/mod/topic/<int:tid>/<act>', methods=['POST'])
def mod_topic(tid, act):
    u = require_role('moderator')
    d = db()
    t = d.execute('SELECT * FROM topics WHERE id=?', (tid,)).fetchone()
    if not t:
        abort(404)
    if act == 'pin':
        d.execute('UPDATE topics SET pinned=? WHERE id=?', (0 if t['pinned'] else 1, tid))
    elif act == 'lock':
        d.execute('UPDATE topics SET locked=? WHERE id=?', (0 if t['locked'] else 1, tid))
    elif act == 'delete':
        if t['user_id'] != u['id'] and ROLE_RANK[u['role']] < ROLE_RANK['admin']:
            pass  # moderator 也可删
        d.execute('DELETE FROM topics WHERE id=?', (tid,))
        d.commit()
        return redirect(url_for('board', bid=t['board_id']))
    d.commit()
    return redirect(url_for('topic', tid=tid))

@app.route('/mod/reply/<int:rid>/delete', methods=['POST'])
def mod_reply(rid):
    require_role('moderator')
    d = db()
    r = d.execute('SELECT * FROM replies WHERE id=?', (rid,)).fetchone()
    if r:
        d.execute('DELETE FROM replies WHERE id=?', (rid,))
        d.commit()
        flash('回复已删除', 'ok')
    return redirect(url_for('topic', tid=r['topic_id']))

# ---------------------------------------------------------------- drafts 草稿箱
@app.route('/drafts')
def drafts():
    u = require_login()
    if not u:
        return redirect(url_for('login'))
    d = db()
    rows = d.execute('''SELECT dr.*, 
                        (SELECT COUNT(*) FROM draft_files df WHERE df.draft_id=dr.id) fc,
                        (SELECT COALESCE(SUM(df.size),0) FROM draft_files df WHERE df.draft_id=dr.id) fsize
                        FROM drafts dr WHERE dr.user_id=? ORDER BY dr.created_at DESC''',
                     (u['id'],)).fetchall()
    return render_template('drafts.html', drafts=rows)

@app.route('/drafts/new', methods=['POST'])
def draft_create():
    u = require_login()
    if not u:
        return redirect(url_for('login'))
    d = db()
    now = datetime.now().strftime('%Y-%m-%d %H:%M:%S')
    cur = d.execute('INSERT INTO drafts (user_id, title, body, created_at) VALUES (?,?,?,?)',
                    (u['id'], request.form.get('title', '未命名草稿')[:120], '', now))
    did = cur.lastrowid
    for f in request.files.getlist('files'):
        if f and f.filename:
            try:
                orig, stored, size = save_attachment(f, u['role'])
                d.execute('''INSERT INTO draft_files (draft_id, user_id, fname, stored, size, created_at)
                             VALUES (?,?,?,?,?,?)''', (did, u['id'], orig, stored, size, now))
            except ValueError as e:
                flash(str(e), 'error')
    d.commit()
    return redirect(url_for('draft_view', did=did))

@app.route('/drafts/<int:did>', methods=['GET', 'POST'])
def draft_view(did):
    u = require_login()
    if not u:
        return redirect(url_for('login'))
    d = db()
    dr = d.execute('SELECT * FROM drafts WHERE id=? AND user_id=?', (did, u['id'])).fetchone()
    if not dr:
        abort(404)
    if request.method == 'POST':
        title = request.form.get('title', '').strip()[:120]
        body = request.form.get('body', '')
        d.execute('UPDATE drafts SET title=?, body=? WHERE id=?', (title or '未命名草稿', body, did))
        for f in request.files.getlist('files'):
            if f and f.filename:
                try:
                    orig, stored, size = save_attachment(f, u['role'])
                    d.execute('''INSERT INTO draft_files (draft_id, user_id, fname, stored, size, created_at)
                                 VALUES (?,?,?,?,?,?)''', (did, u['id'], orig, stored, size, now_s()))
                except ValueError as e:
                    flash(str(e), 'error')
        d.commit()
        return redirect(url_for('draft_view', did=did))
    files = d.execute('SELECT * FROM draft_files WHERE draft_id=? ORDER BY id', (did,)).fetchall()
    return render_template('draft_view.html', dr=dr, files=files)

def now_s():
    return datetime.now().strftime('%Y-%m-%d %H:%M:%S')

@app.route('/drafts/<int:did>/delete', methods=['POST'])
def draft_delete(did):
    u = require_login()
    if not u:
        return redirect(url_for('login'))
    d = db()
    dr = d.execute('SELECT * FROM drafts WHERE id=? AND user_id=?', (did, u['id'])).fetchone()
    if dr:
        # 同时删掉草稿附件的物理文件
        for f in d.execute('SELECT stored FROM draft_files WHERE draft_id=?', (did,)).fetchall():
            p = os.path.join(FILE_DIR, f['stored'])
            if os.path.exists(p):
                os.remove(p)
        d.execute('DELETE FROM drafts WHERE id=?', (did,))
        d.commit()
        flash('草稿已删除', 'ok')
    return redirect(url_for('drafts'))

@app.route('/drafts/<int:did>/publish', methods=['POST'])
def draft_publish(did):
    u = require_login()
    if not u:
        return redirect(url_for('login'))
    if u['role'] == 'banned':
        abort(403)
    d = db()
    dr = d.execute('SELECT * FROM drafts WHERE id=? AND user_id=?', (did, u['id'])).fetchone()
    if not dr:
        abort(404)
    bid = request.form.get('board', type=int)
    b = d.execute('SELECT * FROM boards WHERE id=?', (bid,)).fetchone()
    if not b:
        abort(404)
    now = datetime.now().strftime('%Y-%m-%d %H:%M:%S')
    cur = d.execute('''INSERT INTO topics (board_id, user_id, title, body, created_at, last_reply_at)
                       VALUES (?,?,?,?,?,?)''', (bid, u['id'], dr['title'] or '未命名主题', dr['body'], now, now))
    tid = cur.lastrowid
    # 迁移草稿附件到帖子
    d.execute('UPDATE attachments SET topic_id=? WHERE rowid IN (SELECT rowid FROM draft_files WHERE draft_id=?)', (tid, did)) if False else None
    for f in d.execute('SELECT * FROM draft_files WHERE draft_id=?', (did,)).fetchall():
        d.execute('''INSERT INTO attachments (topic_id, user_id, fname, stored, size, created_at)
                     VALUES (?,?,?,?,?,?)''', (tid, u['id'], f['fname'], f['stored'], f['size'], f['created_at']))
    d.execute('DELETE FROM draft_files WHERE draft_id=?', (did,))
    d.execute('DELETE FROM drafts WHERE id=?', (did,))
    d.commit()
    flash('草稿已发布为主题', 'ok')
    return redirect(url_for('topic', tid=tid))

# ---------------------------------------------------------------- uploads serving
@app.route('/uploads/avatars/<fname>')
def serve_avatar(fname):
    return send_from_directory(AVATAR_DIR, fname)

@app.route('/uploads/files/<fname>')
def serve_file(fname):
    # 下载时恢复原始文件名 (attachments/draft_files 里存了 orig fname)
    d = db()
    row = d.execute('SELECT fname FROM attachments WHERE stored=? UNION ALL SELECT fname FROM draft_files WHERE stored=? LIMIT 1',
                    (fname, fname)).fetchone()
    if not row:
        abort(404)
    orig = row['fname']
    return send_from_directory(FILE_DIR, fname, download_name=orig, as_attachment=True)

# 草稿附件走同一存储目录, 但访问需要登录且校验归属
@app.route('/uploads/draft/<int:did>/<fname>')
def serve_draft_file(did, fname):
    u = current_user()
    if not u:
        abort(403)
    d = db()
    row = d.execute('SELECT id FROM draft_files WHERE draft_id=? AND stored=? AND user_id=?',
                    (did, fname, u['id'])).fetchone()
    if not row:
        abort(404)
    return send_from_directory(FILE_DIR, fname)

# ---------------------------------------------------------------- chat (群聊)
ALLOWED_CHAT_IMG = {'.jpg', '.jpeg', '.png', '.gif', '.webp', '.bmp'}
ALLOWED_CHAT_AUDIO = {'.webm', '.ogg', '.mp3', '.wav', '.m4a', '.aac', '.opus'}

@app.route('/chat')
def chat():
    u = require_login()
    if not u:
        return redirect(url_for('login'))
    return render_template('chat.html')

@app.route('/chat/api/list')
def chat_list():
    u = current_user()
    if not u:
        return {'error': 'login'}, 403
    d = db()
    after = request.args.get('after', 0, type=int)
    rows = d.execute('''SELECT c.*, u.username, u.avatar, u.role FROM chat_msgs c
                        JOIN users u ON u.id=c.user_id
                        WHERE c.id > ? ORDER BY c.id DESC LIMIT 80''', (after,)).fetchall()
    rows = list(reversed(rows))
    return {'me': {'id': u['id'], 'role': u['role']},
            'msgs': [{'id': r['id'], 'uid': r['user_id'], 'uname': r['username'],
                      'avatar': r['avatar'], 'role': r['role'],
                      'body': r['body'], 'fname': r['fname'], 'stored': r['stored'],
                      'size': r['size'], 'is_voice': r['is_voice'], 'duration': r['duration'],
                      'time': r['created_at'][11:16]} for r in rows]}

@app.route('/chat/api/send', methods=['POST'])
def chat_send():
    u = current_user()
    if not u:
        return {'error': 'login'}, 403
    if u['role'] == 'banned':
        return {'error': 'banned'}, 403
    d = db()
    now = datetime.now().strftime('%Y-%m-%d %H:%M:%S')
    body = (request.form.get('body') or '').strip()
    fname, stored, size, is_voice, duration = '', '', 0, 0, 0
    f = request.files.get('file')
    if f and f.filename:
        ext = os.path.splitext(f.filename)[1].lower()
        kind = request.form.get('kind', '')
        if kind == 'voice':
            if ext not in ALLOWED_CHAT_AUDIO:
                return {'error': '不支持的语音格式'}, 400
            is_voice = 1
            try:
                duration = min(int(request.form.get('duration', 0) or 0), 600)
            except Exception:
                duration = 0
        else:
            if ext not in ALLOWED_CHAT_IMG:
                return {'error': '聊天只支持图片 (jpg/png/gif/webp/bmp)'}, 400
        data = f.read()
        if len(data) > 10 * 1024 * 1024:
            return {'error': '聊天文件最大 10MB'}, 400
        stored = secrets.token_hex(10) + ext
        with open(os.path.join(FILE_DIR, stored), 'wb') as out:
            out.write(data)
        fname = f.filename[:80]
        size = len(data)
    if not body and not stored:
        return {'error': 'empty'}, 400
    cur = d.execute('''INSERT INTO chat_msgs (user_id, body, fname, stored, size, is_voice, duration, created_at)
                       VALUES (?,?,?,?,?,?,?,?)''',
                    (u['id'], body[:1000], fname, stored, size, is_voice, duration, now))
    d.commit()
    return {'ok': True, 'id': cur.lastrowid}

@app.route('/chat/api/del/<int:mid>', methods=['POST'])
def chat_del(mid):
    u = current_user()
    if not u:
        return {'error': 'login'}, 403
    d = db()
    m = d.execute('SELECT * FROM chat_msgs WHERE id=?', (mid,)).fetchone()
    if not m:
        return {'error': 'notfound'}, 404
    if m['user_id'] != u['id'] and ROLE_RANK[u['role']] < ROLE_RANK['moderator']:
        return {'error': 'forbidden'}, 403
    if m['stored']:
        p = os.path.join(FILE_DIR, m['stored'])
        if os.path.exists(p):
            os.remove(p)
    d.execute('DELETE FROM chat_msgs WHERE id=?', (mid,))
    d.commit()
    return {'ok': True}

@app.route('/chat/img/<fname>')
def chat_img(fname):
    u = current_user()
    if not u:
        abort(403)
    row = db().execute('SELECT id FROM chat_msgs WHERE stored=?', (fname,)).fetchone()
    if not row:
        abort(404)
    resp = send_from_directory(FILE_DIR, fname)
    resp.headers['Cache-Control'] = 'private, max-age=86400'
    return resp

@app.route('/chat/voice/<fname>')
def chat_voice(fname):
    u = current_user()
    if not u:
        abort(403)
    row = db().execute('SELECT id FROM chat_msgs WHERE stored=?', (fname,)).fetchone()
    if not row:
        abort(404)
    return send_from_directory(FILE_DIR, fname)

# ---------------------------------------------------------------- 临时聊天室 (限时, 一人一房)
TEMP_DURATIONS = {10: '10分钟', 30: '30分钟', 60: '1小时'}

def temp_room_cleanup(d):
    """惰性清理过期房间: 删消息文件、消息、房间"""
    now = datetime.now().strftime('%Y-%m-%d %H:%M:%S')
    expired = d.execute('SELECT id FROM temp_rooms WHERE expires_at <= ?', (now,)).fetchall()
    for r in expired:
        storeds = [row['stored'] for row in d.execute('SELECT stored FROM temp_msgs WHERE room_id=? AND stored != ""', (r['id'],)).fetchall()]
        for s_ in storeds:
            p = os.path.join(FILE_DIR, s_)
            if os.path.exists(p):
                try:
                    os.remove(p)
                except OSError:
                    pass
        d.execute('DELETE FROM temp_msgs WHERE room_id=?', (r['id'],))
        d.execute('DELETE FROM temp_room_members WHERE room_id=?', (r['id'],))
        d.execute('DELETE FROM temp_rooms WHERE id=?', (r['id'],))
    if expired:
        d.commit()
    return len(expired)

def temp_room_member(d, rid, uid):
    return d.execute('SELECT 1 FROM temp_room_members WHERE room_id=? AND user_id=?', (rid, uid)).fetchone() is not None

@app.route('/troom')
def troom_home():
    u = require_login()
    if not u:
        return redirect(url_for('login'))
    d = db()
    temp_room_cleanup(d)
    now = datetime.now().strftime('%Y-%m-%d %H:%M:%S')
    mine = [dict(r) for r in d.execute('''SELECT t.*, (SELECT COUNT(*) FROM temp_room_members m WHERE m.room_id=t.id) members
                        FROM temp_rooms t WHERE t.owner_id=? AND t.expires_at > ?''', (u['id'], now)).fetchall()]
    joined = [dict(r) for r in d.execute('''SELECT t.*, tu.username owner_name,
                          (SELECT COUNT(*) FROM temp_room_members m WHERE m.room_id=t.id) members
                          FROM temp_rooms t
                          JOIN temp_room_members m2 ON m2.room_id=t.id AND m2.user_id=?
                          JOIN users tu ON tu.id=t.owner_id
                          WHERE t.owner_id != ? AND t.expires_at > ?''', (u['id'], u['id'], now)).fetchall()]
    for r in mine:
        left = (datetime.strptime(r['expires_at'], '%Y-%m-%d %H:%M:%S') - datetime.now()).total_seconds()
        r['mins_left'] = max(0, int(left // 60))
    for r in joined:
        left = (datetime.strptime(r['expires_at'], '%Y-%m-%d %H:%M:%S') - datetime.now()).total_seconds()
        r['mins_left'] = max(0, int(left // 60))
    return render_template('troom.html', mine=mine, joined=joined, durations=TEMP_DURATIONS)

@app.route('/troom/api/create', methods=['POST'])
def troom_create():
    u = current_user()
    if not u:
        return {'error': 'login'}, 403
    if u['role'] == 'banned':
        return {'error': 'banned'}, 403
    name = (request.form.get('name') or '').strip()[:30] or '临时聊天室'
    duration = request.form.get('duration', type=int)
    if duration not in TEMP_DURATIONS:
        return {'error': '无效的时长'}, 400
    d = db()
    temp_room_cleanup(d)
    now = datetime.now().strftime('%Y-%m-%d %H:%M:%S')
    # 一人限一个未过期房间
    exists = d.execute('SELECT id, name, expires_at FROM temp_rooms WHERE owner_id=? AND expires_at > ?',
                       (u['id'], now)).fetchone()
    if exists:
        left = int((datetime.strptime(exists['expires_at'], '%Y-%m-%d %H:%M:%S') - datetime.now()).total_seconds() // 60)
        return {'error': f'你已有一个临时房间「{exists["name"]}」，剩 {left} 分钟。到期后才能创建新房间。'}, 400
    token = secrets.token_urlsafe(6)
    expires = (datetime.now() + timedelta(minutes=duration)).strftime('%Y-%m-%d %H:%M:%S')
    cur = d.execute('INSERT INTO temp_rooms (token, name, owner_id, expires_at, created_at) VALUES (?,?,?,?,?)',
                    (token, name, u['id'], expires, now))
    d.execute('INSERT INTO temp_room_members (room_id, user_id, joined_at) VALUES (?,?,?)', (cur.lastrowid, u['id'], now))
    d.commit()
    return {'ok': True, 'id': cur.lastrowid, 'token': token}

@app.route('/troom/api/join', methods=['POST'])
def troom_join():
    u = current_user()
    if not u:
        return {'error': 'login'}, 403
    if u['role'] == 'banned':
        return {'error': 'banned'}, 403
    token = (request.form.get('token') or request.json.get('token') if request.is_json else request.form.get('token')) or ''
    token = token.strip()
    d = db()
    temp_room_cleanup(d)
    now = datetime.now().strftime('%Y-%m-%d %H:%M:%S')
    r = d.execute('SELECT * FROM temp_rooms WHERE token=? AND expires_at > ?', (token, now)).fetchone()
    if not r:
        return {'error': '房间不存在或已过期'}, 404
    if not temp_room_member(d, r['id'], u['id']):
        d.execute('INSERT OR IGNORE INTO temp_room_members (room_id, user_id, joined_at) VALUES (?,?,?)',
                  (r['id'], u['id'], now))
        d.commit()
    return {'ok': True, 'id': r['id'], 'name': r['name']}

@app.route('/troom/api/dissolve/<int:rid>', methods=['POST'])
def troom_dissolve(rid):
    u = current_user()
    if not u:
        return {'error': 'login'}, 403
    d = db()
    r = d.execute('SELECT * FROM temp_rooms WHERE id=?', (rid,)).fetchone()
    if not r:
        return {'error': 'notfound'}, 404
    if r['owner_id'] != u['id'] and ROLE_RANK[u['role']] < ROLE_RANK['admin']:
        return {'error': '只有房主能解散'}, 403
    storeds = [row['stored'] for row in d.execute('SELECT stored FROM temp_msgs WHERE room_id=? AND stored != ""', (rid,)).fetchall()]
    for s_ in storeds:
        p = os.path.join(FILE_DIR, s_)
        if os.path.exists(p):
            try:
                os.remove(p)
            except OSError:
                pass
    d.execute('DELETE FROM temp_msgs WHERE room_id=?', (rid,))
    d.execute('DELETE FROM temp_room_members WHERE room_id=?', (rid,))
    d.execute('DELETE FROM temp_rooms WHERE id=?', (rid,))
    d.commit()
    return {'ok': True}

@app.route('/troom/<int:rid>')
def troom_view(rid):
    u = require_login()
    if not u:
        return redirect(url_for('login'))
    d = db()
    temp_room_cleanup(d)
    r = d.execute('SELECT * FROM temp_rooms WHERE id=?', (rid,)).fetchone()
    if not r:
        flash('房间不存在或已过期', 'error')
        return redirect(url_for('troom_home'))
    if not temp_room_member(d, rid, u['id']) and r['owner_id'] != u['id']:
        flash('你不是房间成员', 'error')
        return redirect(url_for('troom_home'))
    left = int((datetime.strptime(r['expires_at'], '%Y-%m-%d %H:%M:%S') - datetime.now()).total_seconds())
    if left <= 0:
        flash('房间已过期', 'error')
        return redirect(url_for('troom_home'))
    members = d.execute('''SELECT u.username, u.avatar, u.role FROM temp_room_members m
                           JOIN users u ON u.id=m.user_id WHERE m.room_id=? ORDER BY m.joined_at''', (rid,)).fetchall()
    return render_template('troom_chat.html', room=r, members=members, mins_left=max(0, left // 60))

def _troom_msg_payload(rows):
    return [{'id': r['id'], 'uid': r['user_id'], 'uname': r['username'],
             'avatar': r['avatar'], 'role': r['role'],
             'body': r['body'], 'fname': r['fname'], 'stored': r['stored'],
             'size': r['size'], 'is_voice': r['is_voice'], 'duration': r['duration'],
             'time': r['created_at'][11:16]} for r in rows]

@app.route('/troom/api/<int:rid>/list')
def troom_list(rid):
    u = current_user()
    if not u:
        return {'error': 'login'}, 403
    d = db()
    temp_room_cleanup(d)
    r = d.execute('SELECT * FROM temp_rooms WHERE id=?', (rid,)).fetchone()
    if not r:
        return {'error': 'expired'}, 404
    if not temp_room_member(d, rid, u['id']) and r['owner_id'] != u['id']:
        return {'error': 'forbidden'}, 403
    after = request.args.get('after', 0, type=int)
    rows = d.execute('''SELECT tm.*, u.username, u.avatar, u.role FROM temp_msgs tm
                        JOIN users u ON u.id=tm.user_id
                        WHERE tm.room_id=? AND tm.id > ? ORDER BY tm.id DESC LIMIT 80''', (rid, after)).fetchall()
    rows = list(reversed(rows))
    left = int((datetime.strptime(r['expires_at'], '%Y-%m-%d %H:%M:%S') - datetime.now()).total_seconds())
    members = d.execute('''SELECT u.username, u.avatar, u.role FROM temp_room_members m
                           JOIN users u ON u.id=m.user_id WHERE m.room_id=? ORDER BY m.joined_at''', (rid,)).fetchall()
    return {'me': {'id': u['id'], 'role': u['role']},
            'room': {'name': r['name'], 'token': r['token'], 'owner_id': r['owner_id'],
                     'secs_left': max(0, left), 'members': [dict(m) for m in members]},
            'msgs': _troom_msg_payload(rows)}

@app.route('/troom/api/<int:rid>/send', methods=['POST'])
def troom_send(rid):
    u = current_user()
    if not u:
        return {'error': 'login'}, 403
    if u['role'] == 'banned':
        return {'error': 'banned'}, 403
    d = db()
    temp_room_cleanup(d)
    r = d.execute('SELECT * FROM temp_rooms WHERE id=?', (rid,)).fetchone()
    if not r:
        return {'error': '房间已过期'}, 404
    if datetime.strptime(r['expires_at'], '%Y-%m-%d %H:%M:%S') <= datetime.now():
        return {'error': '房间已过期'}, 404
    if not temp_room_member(d, rid, u['id']) and r['owner_id'] != u['id']:
        return {'error': 'forbidden'}, 403
    now = datetime.now().strftime('%Y-%m-%d %H:%M:%S')
    body = (request.form.get('body') or '').strip()
    fname, stored, size, is_voice, duration = '', '', 0, 0, 0
    f = request.files.get('file')
    if f and f.filename:
        ext = os.path.splitext(f.filename)[1].lower()
        kind = request.form.get('kind', '')
        if kind == 'voice':
            if ext not in ALLOWED_CHAT_AUDIO:
                return {'error': '不支持的语音格式'}, 400
            is_voice = 1
            try:
                duration = min(int(request.form.get('duration', 0) or 0), 600)
            except Exception:
                duration = 0
        else:
            if ext not in ALLOWED_CHAT_IMG:
                return {'error': '聊天只支持图片 (jpg/png/gif/webp/bmp)'}, 400
        data = f.read()
        if len(data) > 10 * 1024 * 1024:
            return {'error': '聊天文件最大 10MB'}, 400
        stored = secrets.token_hex(10) + ext
        with open(os.path.join(FILE_DIR, stored), 'wb') as out:
            out.write(data)
        fname = f.filename[:80]
        size = len(data)
    if not body and not stored:
        return {'error': 'empty'}, 400
    cur = d.execute('''INSERT INTO temp_msgs (room_id, user_id, body, fname, stored, size, is_voice, duration, created_at)
                       VALUES (?,?,?,?,?,?,?,?,?)''',
                    (rid, u['id'], body[:1000], fname, stored, size, is_voice, duration, now))
    d.commit()
    return {'ok': True, 'id': cur.lastrowid}

@app.route('/troom/api/<int:rid>/del/<int:mid>', methods=['POST'])
def troom_del(rid, mid):
    u = current_user()
    if not u:
        return {'error': 'login'}, 403
    d = db()
    m = d.execute('SELECT * FROM temp_msgs WHERE id=? AND room_id=?', (mid, rid)).fetchone()
    if not m:
        return {'error': 'notfound'}, 404
    r = d.execute('SELECT owner_id FROM temp_rooms WHERE id=?', (rid,)).fetchone()
    is_owner = r and r['owner_id'] == u['id']
    if m['user_id'] != u['id'] and not is_owner and ROLE_RANK[u['role']] < ROLE_RANK['moderator']:
        return {'error': 'forbidden'}, 403
    if m['stored']:
        p = os.path.join(FILE_DIR, m['stored'])
        if os.path.exists(p):
            os.remove(p)
    d.execute('DELETE FROM temp_msgs WHERE id=?', (mid,))
    d.commit()
    return {'ok': True}

@app.route('/troom/img/<fname>')
def troom_img(fname):
    u = current_user()
    if not u:
        abort(403)
    row = db().execute('SELECT id FROM temp_msgs WHERE stored=?', (fname,)).fetchone()
    if not row:
        abort(404)
    resp = send_from_directory(FILE_DIR, fname)
    resp.headers['Cache-Control'] = 'private, max-age=3600'
    return resp

@app.route('/troom/voice/<fname>')
def troom_voice(fname):
    u = current_user()
    if not u:
        abort(403)
    row = db().execute('SELECT id FROM temp_msgs WHERE stored=?', (fname,)).fetchone()
    if not row:
        abort(404)
    return send_from_directory(FILE_DIR, fname)

# ---------------------------------------------------------------- run
if __name__ == '__main__':
    app.run(host='127.0.0.1', port=18080, threaded=True)
