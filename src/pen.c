#define _GNU_SOURCE
#include <errno.h>
#include <fcntl.h>
#include <linux/input.h>
#include <signal.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/file.h>
#include <sys/ioctl.h>
#include <sys/stat.h>
#include <time.h>
#include <unistd.h>

#ifdef __arm__
_Static_assert(sizeof(struct input_event) == 16, "unexpected ARM evdev ABI");
#endif

#define TICKET "/home/root/remath/armed"
static int fd = -1, failed;
static volatile sig_atomic_t stopped;
static void stop(int sig) { stopped = sig; }

static int axis(int code, int expected) {
    struct input_absinfo a;
    return ioctl(fd, EVIOCGABS(code), &a) == 0 && a.minimum == 0 && abs(a.maximum - expected) <= 2;
}

static int bit(unsigned char *bits, int code) { return bits[code / 8] & (1 << (code % 8)); }

static int ready(void) {
    unsigned char keys[KEY_MAX / 8 + 1] = {0};
    return ioctl(fd, EVIOCGBIT(EV_KEY, sizeof keys), keys) > 0 && bit(keys, BTN_TOOL_PEN) &&
           bit(keys, BTN_STYLUS) && bit(keys, BTN_TOUCH) && axis(ABS_X, 20966) &&
           axis(ABS_Y, 15725) && axis(ABS_PRESSURE, 4095) &&
           ioctl(fd, EVIOCGKEY(sizeof keys), keys) > 0 && !bit(keys, BTN_TOOL_PEN) &&
           !bit(keys, BTN_TOOL_RUBBER) && !bit(keys, BTN_TOUCH);
}

static void event(int type, int code, int value) {
    struct input_event e = {.type = type, .code = code, .value = value};
    if (fd < 0)
        printf("%d %d %d\n", type, code, value);
    else if (write(fd, &e, sizeof e) != sizeof e)
        failed = 1;
}

static void frame(void) {
    event(EV_SYN, SYN_REPORT, 0);
    if (fd >= 0)
        usleep(5000);
}

static int left = 642, top = 890;

static int coordinate(const char *s, int low, int high) {
    if (!*s || strlen(s) > 4 || strspn(s, "0123456789") != strlen(s))
        return -1;
    int n = atoi(s);
    return n >= low && n <= high ? n : -1;
}

static void position(int x, int y) {
    x += left - 642;
    y += top - 890;
    // Portrait, 1404 x 1872. The physical sensor is rotated by 270 degrees.
    event(EV_ABS, ABS_X, (1871 - y) * 20966 / 1871);
    event(EV_ABS, ABS_Y, x * 15725 / 1403);
}

static void lift(void) {
    event(EV_ABS, ABS_PRESSURE, 0);
    event(EV_KEY, BTN_TOUCH, 0);
    event(EV_ABS, ABS_DISTANCE, 40);
    frame();
    event(EV_KEY, BTN_TOOL_PEN, 0);
    frame();
}

typedef struct {
    int x, y;
} Point;
static void stroke(const Point *p, int n) {
    if (failed || stopped)
        return;
    event(EV_KEY, BTN_TOOL_PEN, 1);
    position(p->x, p->y);
    event(EV_ABS, ABS_DISTANCE, 20);
    frame();
    event(EV_ABS, ABS_DISTANCE, 0);
    event(EV_KEY, BTN_TOUCH, 1);
    event(EV_ABS, ABS_PRESSURE, 1400);
    frame();
    for (int i = 1; i < n; i++) {
        int dx = p[i].x - p[i - 1].x, dy = p[i].y - p[i - 1].y;
        int steps = (abs(dx) + abs(dy) + 4) / 5;
        for (int k = 1; k <= steps && !failed && !stopped; k++) {
            position(p[i - 1].x + dx * k / steps, p[i - 1].y + dy * k / steps);
            frame();
        }
    }
    lift();
}

#include "ink.h"
#include "record.h"

static void draw_answer(const char *s) {
    int step = imin(64, 124 / (int)strlen(s));
    int height = imin(90, step * 2);
    for (int i = 0; s[i] && !failed && !stopped; i++) {
        const Glyph *g = letters;
        while (g->label && g->label != s[i])
            g++;
        if (!g->label)
            return;
        Point pts[32];
        int n = 0;
        const char *p = g->path;
        for (;;) {
            if (!*p || *p == ' ') {
                if (n)
                    stroke(pts, n);
                if (!*p)
                    break;
                p++;
                n = 0;
                continue;
            }
            pts[n++] = (Point){642 + i * step + (p[0] - '0') * (step - 5) / 9,
                               890 + (90 - height) / 2 + (p[1] - '0') * height / 9};
            p += 2;
        }
    }
}

int main(int argc, char **argv) {
    if (argc == 4 && !strcmp(argv[1], "--learn"))
        return learn_digit(argv[2], argv[3]);
    if ((argc == 3 && !strcmp(argv[1], "--row")) || argc == 7 ||
        (argc == 2 && (!strcmp(argv[1], "--record") || !strcmp(argv[1], "--stop"))))
        return ink_command(argc, argv);
    if (argc == 5) {
        const char *s = argv[4];
        if (!*s || strlen(s) > 8)
            return 2;
        if (*s == '-')
            s++;
        size_t whole = strspn(s, "0123456789");
        if (!whole)
            return 2;
        s += whole;
        if (*s == '.') {
            s++;
            size_t decimals = strspn(s, "0123456789");
            if (!decimals || decimals > 4)
                return 2;
            s += decimals;
        }
        if (*s)
            return 2;
    }
    if (argc == 4 || argc == 5) {
        left = coordinate(argv[2], 140, 1140);
        top = coordinate(argv[3], 140, 1640);
        if (left < 0 || top < 0)
            return 2;
    } else if (argc != 2)
        return 2;
    if (argc == 2 && !strcmp(argv[1], "--probe")) {
        fd = open("/dev/input/event1", O_RDONLY | O_NONBLOCK | O_NOFOLLOW | O_CLOEXEC);
        if (fd < 0 || !ready()) {
            fputs("Check event1 capabilities and move the pen away\n", stderr);
            return 4;
        }
        puts("Digitizer capabilities match");
        return 0;
    }
    if (argc == 5 && !strcmp(argv[1], "--answer")) {
        struct stat s;
        if (lstat(TICKET, &s) || !S_ISREG(s.st_mode) || s.st_uid || time(NULL) < s.st_mtime ||
            time(NULL) - s.st_mtime > 60 || unlink(TICKET)) {
            fputs("Missing or expired one-shot authorization\n", stderr);
            return 3;
        }
        fd = open("/dev/input/event1", O_WRONLY | O_NONBLOCK | O_NOFOLLOW | O_CLOEXEC);
        if (fd < 0 || flock(fd, LOCK_EX | LOCK_NB) || !ready()) {
            fputs("Digitizer unavailable, unexpected or busy\n", stderr);
            return 4;
        }
        signal(SIGTERM, stop);
        signal(SIGINT, stop);
        signal(SIGHUP, stop);
    } else if (strcmp(argv[1], "--simulate"))
        return 2;
    if (argc == 5) {
        draw_answer(argv[4]);
        return failed || stopped ? 5 : 0;
    }
    const Point four[] = {{680, 890}, {642, 947}, {699, 947}};
    const Point stem[] = {{685, 890}, {685, 980}};
    const Point two[] = {{712, 909}, {720, 896}, {733, 890}, {750, 893}, {759, 904},
                         {758, 919}, {749, 933}, {710, 978}, {764, 978}};
    stroke(four, 3);
    stroke(stem, 2);
    stroke(two, 9);
    return failed || stopped ? 5 : 0;
}
