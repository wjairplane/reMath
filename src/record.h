// One explicitly started, time-limited digitizer reader. All ink stays in RAM.
#include <poll.h>
#include <sys/socket.h>
#include <sys/un.h>

#ifndef INK_SOCKET
#define INK_SOCKET "/home/root/remath/ink.sock"
#endif
static const struct sockaddr_un endpoint = {.sun_family = AF_UNIX, .sun_path = INK_SOCKET};
typedef struct {
    int x, y, w, h, count;
} Request;
typedef struct {
    Ink ink;
    int x, y, down;
} Reader;

static void record_event(Reader *r, struct input_event e) {
    if (e.type == EV_ABS) {
        if (e.code == ABS_X)
            r->x = e.value;
        if (e.code == ABS_Y)
            r->y = e.value;
    }
    if (e.type == EV_KEY && e.code == BTN_TOUCH) {
        if (e.value && !r->down && r->ink.n < MAX_LINES)
            r->ink.lines[r->ink.n].n = 0;
        if (!e.value && r->down && r->ink.n < MAX_LINES && r->ink.lines[r->ink.n].n)
            r->ink.n++;
        r->down = e.value;
    }
    if (e.type == EV_SYN && e.code == SYN_REPORT && r->down && r->ink.n < MAX_LINES && r->x >= 0 &&
        r->x <= 20966 && r->y >= 0 && r->y <= 15725)
        add_point(&r->ink.lines[r->ink.n], (r->y * 1403 + 7862) / 15725,
                  1871 - (r->x * 1871 + 10483) / 20966);
}

static int request_ink(Request q, int review) {
    int s = socket(AF_UNIX, SOCK_SEQPACKET | SOCK_CLOEXEC, 0);
    if (s < 0 || connect(s, (const struct sockaddr *)&endpoint, sizeof endpoint))
        return 6;
    if (send(s, &q, sizeof q, MSG_NOSIGNAL) != sizeof q)
        return 6;
    struct pollfd p = {s, POLLIN, 0};
    Reading answer = {0};
    if (poll(&p, 1, 1200) <= 0 || recv(s, &answer, sizeof answer, 0) != sizeof answer)
        return 6;
    close(s);
    if (q.count == -1) {
        puts(answer.text);
        return 0;
    }
    if (q.w) {
        fprintf(stderr, "%d,%d,%d\n", q.count, answer.enclosed, answer.groups);
        puts(answer.text);
        if (review && answer.groups > 0 && answer.groups <= 24) {
            for (int i = 0; i < 24 && answer.text[i]; i++) {
                if (memchr(answer.samples[i], 1, sizeof(Mask)))
                    for (size_t j = 0; j < sizeof(Mask); j++)
                        putchar('0' + answer.samples[i][j]);
                else
                    putchar('-');
                putchar('\n');
            }
        }
    }
    return 0;
}

static int serve(int dev, int server) {
    static Reader r;
    struct input_absinfo axis;
    if (!ioctl(dev, EVIOCGABS(ABS_X), &axis))
        r.x = axis.value;
    if (!ioctl(dev, EVIOCGABS(ABS_Y), &axis))
        r.y = axis.value;
    struct pollfd p[2] = {{dev, POLLIN, 0}, {server, POLLIN, 0}};
    struct timespec start, now;
    clock_gettime(CLOCK_BOOTTIME, &start);
    while (!stopped) {
        clock_gettime(CLOCK_BOOTTIME, &now);
        if (now.tv_sec - start.tv_sec >= 60)
            break;
        int n = poll(p, 2, 1000);
        if (n < 0 || p[0].revents & (POLLERR | POLLNVAL))
            break;
        if (p[0].revents & POLLIN) {
            struct input_event batch[64];
            ssize_t len = read(dev, batch, sizeof batch);
            if (len <= 0 || len % sizeof batch[0])
                break;
            for (size_t i = 0; i < (size_t)len / sizeof batch[0]; i++) {
                if (batch[i].type == EV_SYN && batch[i].code == SYN_DROPPED)
                    return 6;
                record_event(&r, batch[i]);
            }
        } else if (p[0].revents & POLLHUP)
            break;
        if (p[1].revents & POLLIN) {
            int client = accept(server, NULL, NULL);
            if (client < 0)
                break;
            Request q;
            Reading answer = {0};
            struct pollfd wait = {client, POLLIN, 0};
            if (poll(&wait, 1, 250) > 0 && recv(client, &q, sizeof q, 0) == sizeof q) {
                if (q.count == -1) {
                    if (r.down)
                        strcpy(answer.text, "pen down");
                    else
                        save_row(&r.ink, q.y, answer.text);
                } else if (q.w > 0 && q.w <= 1404 && q.h > 0 && q.h <= 1872 && q.x >= 0 &&
                           q.x <= 1404 && q.y >= 0 && q.y <= 1872)
                    recognize(&r.ink, q.x, q.y, q.w, q.h, &answer);
                unlink(INK_SOCKET);
                send(client, &answer, sizeof answer, MSG_NOSIGNAL);
                close(client);
                return 0;
            }
            close(client);
        }
    }
    return 6;
}

static int start_reader(int dev) {
    if (dev < 0)
        return 4;
    int server = socket(AF_UNIX, SOCK_SEQPACKET | SOCK_CLOEXEC, 0);
    if (server < 0)
        return 6;
    umask(077);
    if (bind(server, (const struct sockaddr *)&endpoint, sizeof endpoint))
        return 6;
    if (listen(server, 1)) {
        unlink(INK_SOCKET);
        return 6;
    }
    pid_t child = fork();
    if (child < 0) {
        unlink(INK_SOCKET);
        return 6;
    }
    if (child > 0)
        return 0;
    if (setsid() < 0) {
        unlink(INK_SOCKET);
        _exit(6);
    }
    int sink = open("/dev/null", O_RDWR);
    if (sink < 0) {
        unlink(INK_SOCKET);
        _exit(6);
    }
    for (int i = 0; i < 3; i++)
        dup2(sink, i);
    signal(SIGTERM, stop);
    signal(SIGHUP, stop);
    signal(SIGINT, stop);
    if (serve(dev, server))
        unlink(INK_SOCKET);
    _exit(0);
}

static int ink_command(int argc, char **argv) {
    if (argc == 2 && !strcmp(argv[1], "--stop"))
        return request_ink((Request){0}, 0);
    if (argc == 2 && !strcmp(argv[1], "--record")) {
        fd = open("/dev/input/event1", O_RDONLY | O_NONBLOCK | O_NOFOLLOW | O_CLOEXEC);
        if (fd < 0 || !ready())
            return 4;
        return start_reader(fd);
    }
    if (argc == 3 && !strcmp(argv[1], "--row")) {
        int row = coordinate(argv[2], 0, 3);
        if (row < 0)
            return 2;
        return request_ink((Request){.count = -1, .y = row}, 0);
    }
    if (argc != 7)
        return 2;
    Request q = {coordinate(argv[2], 0, 1404), coordinate(argv[3], 0, 1872),
                 coordinate(argv[4], 1, 1404), coordinate(argv[5], 1, 1872),
                 coordinate(argv[6], 0, MAX_LINES)};
    if (q.x < 0 || q.y < 0 || q.w < 1 || q.h < 1 || q.count < 0)
        return 2;
    if (!strcmp(argv[1], "--recognize") || !strcmp(argv[1], "--review"))
        return request_ink(q, !strcmp(argv[1], "--review"));
    if (strcmp(argv[1], "--replay"))
        return 2;
    static Reader r;
    int type, code, value;
    while (scanf("%d%d%d", &type, &code, &value) == 3)
        record_event(&r, (struct input_event){.type = type, .code = code, .value = value});
    Reading answer = {0};
    recognize(&r.ink, q.x, q.y, q.w, q.h, &answer);
    puts(answer.text);
    return 0;
}
