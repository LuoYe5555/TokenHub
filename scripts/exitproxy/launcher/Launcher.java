import java.io.File;

/**
 * node-09 启动壳（2c442097 论坛服专用）：
 * 面板启动命令固定为 java -jar server.jar，这里借壳拉起两个进程：
 *   1. python3 app.py   —— Flask 论坛（已改为监听 127.0.0.1:18080）
 *   2. ./exitproxy      —— socks5+HTTP 复用代理（监听 0.0.0.0:19162 对外）
 * exitproxy 是主进程哨兵：它退出 = 容器退出；论坛进程挂了自动拉起。
 */
public class Launcher {
    public static void main(String[] args) throws Exception {
        String home = System.getenv("HOME") == null ? "/home/container" : System.getenv("HOME");
        File dir = new File(home);
        System.out.println("[launcher] workdir = " + dir);

        // 二进制可能刚上传，补执行位
        new ProcessBuilder("chmod", "+x", new File(dir, "exitproxy").getAbsolutePath())
                .directory(dir).start().waitFor();

        // 论坛进程守护线程：退出后 3 秒拉起
        Thread forumKeeper = new Thread(() -> {
            while (true) {
                try {
                    Process p = new ProcessBuilder("python3", "app.py")
                            .directory(dir)
                            .redirectOutput(new File(dir, "forum.log"))
                            .redirectErrorStream(true)
                            .start();
                    System.out.println("[launcher] 论坛已启动 pid=" + p.hashCode());
                    int code = p.waitFor();
                    System.out.println("[launcher] 论坛退出 code=" + code + "，3 秒后重启");
                } catch (Exception e) {
                    System.out.println("[launcher] 论坛守护异常: " + e);
                }
                try { Thread.sleep(3000); } catch (InterruptedException ie) { return; }
            }
        }, "forum-keeper");
        forumKeeper.setDaemon(true);
        forumKeeper.start();

        // exitproxy 阻塞主线程，它活着容器就是 running
        Process proxy = new ProcessBuilder(new File(dir, "exitproxy").getAbsolutePath())
                .directory(dir).inheritIO().start();
        System.out.println("[launcher] exitproxy 已启动 pid=" + proxy.hashCode());
        int code = proxy.waitFor();
        System.out.println("[launcher] exitproxy 退出 code=" + code + "，容器随之结束");
        System.exit(code == 0 ? 0 : 1);
    }
}
