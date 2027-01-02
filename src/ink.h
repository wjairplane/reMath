// Offline, single-line print recognition. Pairs of digits are x,y vertices
// on a 10x10 grid. A space lifts the pen. The first variant is also output ink.
typedef struct {
    char label;
    const char *path;
} Glyph;
static const Glyph letters[] = {{'0', "4071929779491907011240"},
                                {'1', "145059"},
                                {'2', "022060819284670999"},
                                {'3', "022060819274458597694919"},
                                {'4', "600676 7069"},
                                {'5', "90100434749687693918"},
                                {'6', "8022040719497886744415"},
                                {'7', "009039"},
                                {'8', "458392704010023445758797795919072645"},
                                {'9', "84754414030220609269"},
                                {'-', "0595"},
                                {'.', "48594948"},
                                {'+', "0595 5059"},
                                {'*', "0099 9009"},
                                {'/', "9009"},
                                {'1', "145059 2999"},
                                {'2', "032060819274460899"},
                                {'3', "0090448497794908"},
                                {'4', "600696 6069"},
                                {'4', "000595 6069"},
                                {'5', "001434748597793918 0090"},
                                {'6', "8013030619498986541506"},
                                {'7', "009039 2575"},
                                {'8', "50928426071849988663021050"},
                                {'9', "94907020021454829499"},
                                {'9', "94906020020535849369"},
                                {'0', "4081939779491907012040"},
                                {'(', "90512104061849"},
                                {')', "00518396975909"},
                                {'2', "02206081927409077999"},
                                {'3', "01207091644485794919"},
                                {'4', "400575 6069"},
                                {'5', "012090 200454867939"},
                                {'5', "0190 200484785929"},
                                {'6', "60220408195988766504"},
                                {'6', "502203071959877614"},
                                {'7', "030170918939"},
                                {'9', "9445040220709399"},
                                {'3', "013080924524658696793909"},
                                {'3', "0130809244246586985909"},
                                {'5', "0190 200584967939"},
                                {'5', "022090 20055576874919"},
                                {'7', "051070918389"},
                                {'7', "0520909979"},
                                {'4', "10054595 7079"},
                                {'2', "03115081926309287999"},
                                {'2', "032060829364180989"},
                                {'3', "02307082925424759587794909"},
                                {'3', "0130819273346596985909"},
                                {0, NULL}};

#define MAX_LINES 64
#define MAX_PTS 384
typedef struct {
    int n, l, t, r, b;
    Point p[MAX_PTS];
} Line;
typedef struct {
    int n;
    Line lines[MAX_LINES];
} Ink;
static int imin(int a, int b) { return a < b ? a : b; }
static int imax(int a, int b) { return a > b ? a : b; }
static void add_point(Line *s, int x, int y) {
    if (s->n == MAX_PTS) {
        for (int i = 0; i < MAX_PTS / 2; i++)
            s->p[i] = s->p[i * 2];
        s->n /= 2;
    }
    if (!s->n) {
        s->l = s->r = x;
        s->t = s->b = y;
    }
    s->l = imin(s->l, x);
    s->r = imax(s->r, x);
    s->t = imin(s->t, y);
    s->b = imax(s->b, y);
    s->p[s->n++] = (Point){x, y};
}

#define GRID 21
typedef unsigned char Mask[GRID * GRID];
static void segment(Mask m, int x, int y, int u, int v) {
    int n = imax(1, imax(abs(x - u), abs(y - v)));
    for (int i = 0; i <= n; i++)
        m[(y + (v - y) * i / n) * GRID + x + (u - x) * i / n] = 1;
}
static void template_mask(Mask m, const char *p) {
    int last = -1, y = 0;
    while (*p) {
        if (*p == ' ') {
            last = -1;
            p++;
            continue;
        }
        int x1 = (p[0] - '0') * 20 / 9, y1 = (p[1] - '0') * 20 / 9;
        if (last >= 0)
            segment(m, last, y, x1, y1);
        last = x1;
        y = y1;
        p += 2;
    }
}
// Symmetric nearest-ink distance, with a bounded number of sample points.
static int distance_to(const Mask a, const Mask b) {
    int sum = 0, n = 0;
    Point ref[GRID * GRID];
    int used = 0;
    for (int j = 0; j < GRID * GRID; j++)
        if (b[j])
            ref[used++] = (Point){j % GRID, j / GRID};
    for (int i = 0; i < GRID * GRID; i++)
        if (a[i]) {
            int best = 800;
            for (int j = 0; j < used; j++) {
                int dx = i % GRID - ref[j].x, dy = i / GRID - ref[j].y;
                best = imin(best, dx * dx + dy * dy);
                if (!best)
                    break;
            }
            sum += best;
            n++;
        }
    return n ? sum * 100 / n : 100000;
}

// Normalized shapes only. No position, stroke timing or notebook IDs.
#ifndef DIGITS
#define DIGITS "/home/root/remath/digits.v1"
#endif
#define EXAMPLES 4
static Mask personal[10][EXAMPLES];
static int load_digits(void) {
    int file = open(DIGITS, O_RDONLY | O_NOFOLLOW | O_CLOEXEC);
    if (file < 0)
        return errno == ENOENT;
    ssize_t n = read(file, personal, sizeof personal);
    close(file);
    if (n != sizeof personal) {
        memset(personal, 0, sizeof personal);
        return 0;
    }
    return 1;
}

static int learn_digit(const char *label, const char *bits) {
    if (strlen(label) != 1 || label[0] < '0' || label[0] > '9' || strlen(bits) != sizeof(Mask) ||
        !load_digits())
        return 2;
    Mask sample;
    int used = 0;
    for (size_t i = 0; i < sizeof sample; i++) {
        if (bits[i] != '0' && bits[i] != '1')
            return 2;
        sample[i] = bits[i] - '0';
        used += sample[i];
    }
    if (used < 16)
        return 2;
    // A correction supersedes the same example under an old label.
    for (int d = 0; d < 10; d++)
        for (int i = 0; i < EXAMPLES; i++)
            if (!memcmp(personal[d][i], sample, sizeof sample))
                memset(personal[d][i], 0, sizeof sample);
    Mask *row = personal[label[0] - '0'];
    int slot = 0;
    while (slot < EXAMPLES - 1 && memchr(row[slot], 1, sizeof sample))
        slot++;
    memmove(row + 1, row, slot * sizeof sample);
    memcpy(row[0], sample, sizeof sample);
    int file = open(DIGITS ".new", O_WRONLY | O_CREAT | O_TRUNC | O_NOFOLLOW | O_CLOEXEC, 0600);
    if (file < 0)
        return 6;
    int ok = write(file, personal, sizeof personal) == sizeof personal && !fsync(file);
    if (close(file) || !ok || rename(DIGITS ".new", DIGITS)) {
        unlink(DIGITS ".new");
        return 6;
    }
    puts("saved");
    return 0;
}

// Guided calibration uses fixed screen cells and preserves aspect ratio,
// especially for straight ones, division slashes and subtraction bars.
#define ROWFILE DIGITS ".rows"
#define CELLS 14
static const char labels[] = "0123456789+-*/";
typedef Mask Practice[CELLS];
static Practice rows[EXAMPLES];

static int load_rows(void) {
    memset(rows, 0, sizeof rows);
    int f = open(ROWFILE, O_RDONLY | O_CLOEXEC | O_NOFOLLOW);
    if (f < 0)
        return errno == ENOENT;
    ssize_t n = read(f, rows, sizeof rows);
    close(f);
    if (n == sizeof rows)
        return 1;
    memset(rows, 0, sizeof rows);
    return 0;
}

static void shape(Mask out, Line **lines, int n, int l, int t, int r, int b) {
    int size = imax(1, imax(r - l, b - t));
    for (int i = 0; i < n; i++) {
        Line *line = lines[i];
        int u = 0, v = 0;
        for (int j = 0; j < line->n; j++) {
            int x = 10 + (line->p[j].x * 2 - l - r) * 10 / size;
            int y = 10 + (line->p[j].y * 2 - t - b) * 10 / size;
            segment(out, j ? u : x, j ? v : y, x, y);
            u = x;
            v = y;
        }
    }
}

static void save_row(Ink *ink, int row, char reply[25]) {
    strcpy(reply, "invalid");
    if (row < 0 || row >= 4 || ink->n >= MAX_LINES)
        return;
    int top = 480 + row * 320;
    Practice next = {0};
    for (int c = 0; c < CELLS; c++) {
        int left = 114 + c * 84;
        Line *lines[MAX_LINES];
        int n = 0, l = 1404, t = 1872, r = 0, b = 0;
        for (int i = 0; i < ink->n; i++) {
            Line *a = &ink->lines[i];
            if (!a->n || a->b < top || a->t >= top + 150 || a->r < left || a->l >= left + 84)
                continue;
            if (a->l < left || a->r >= left + 84 || a->t < top || a->b >= top + 150) {
                snprintf(reply, 25, "border %c", labels[c]);
                return;
            }
            lines[n++] = a;
            l = imin(l, a->l);
            r = imax(r, a->r);
            t = imin(t, a->t);
            b = imax(b, a->b);
        }
        if (!n || n > 5 || imax(r - l, b - t) < 16 || (c < 10 && b - t < 16)) {
            snprintf(reply, 25, "retry %c", labels[c]);
            return;
        }
        shape(next[c], lines, n, l, t, r, b);
    }
    strcpy(reply, "storage");
    if (!load_rows())
        return;
    memmove(rows + 1, rows, sizeof rows - sizeof next);
    memcpy(rows[0], next, sizeof next);
    int f = open(ROWFILE ".new", O_WRONLY | O_CREAT | O_TRUNC | O_NOFOLLOW | O_CLOEXEC, 0600);
    if (f < 0)
        return;
    int ok = write(f, rows, sizeof rows) == sizeof rows && !fsync(f);
    if (close(f) || !ok || rename(ROWFILE ".new", ROWFILE)) {
        unlink(ROWFILE ".new");
        return;
    }
    strcpy(reply, "saved");
}

static char calibrated(const Mask ink, int *costs) {
    int best = 301, runner = 301;
    char result = 0;
    for (int c = 0; c < CELLS; c++) {
        int score = 301;
        for (int i = 0; i < EXAMPLES; i++) {
            const unsigned char *ref = rows[i][c];
            if (memchr(ref, 1, sizeof(Mask)))
                score = imin(score, distance_to(ink, ref) + distance_to(ref, ink));
        }
        costs[c] = score;
        if (score < best) {
            runner = best;
            best = score;
            result = labels[c];
        } else
            runner = imin(runner, score);
    }
    // Leave close calls to the ordinary classifier and review UI.
    return best <= 225 && runner - best > imax(24, best / 4) ? result : 0;
}

// Follow the pen from top to bottom. A 2 with a short foot can have
// the same endpoints as ')' but turns back to the right at the bottom.
static int two_with_foot(Line *a, int l, int t, int w, int h) {
    Point start = a->p[0], end = a->p[a->n - 1];
    int reverse = start.y > end.y;
    Point head = reverse ? end : start, foot = reverse ? start : end;
    if (w < 6 || w * 3 < h || head.y - t > h / 3 || head.x - l > w / 3 ||
        (foot.y - t) * 5 < 4 * h)
        return 0;
    int arc = 0;
    for (int i = 0; i < a->n; i++) {
        Point p = a->p[reverse ? a->n - 1 - i : i];
        if ((p.x - l) * 4 >= 3 * w && (p.y - t) * 2 < h)
            arc = 1;
        if (arc && (p.y - t) * 5 >= 4 * h && (p.x - l) * 4 <= w &&
            (foot.x - p.x) * 5 >= 2 * w)
            return 1;
    }
    return 0;
}

static char symbol(Line **s, int n, int l, int t, int r, int b, int height, Mask sample) {
    int w = imax(1, r - l), h = imax(1, b - t);
    if (imax(w, h) < imax(8, height / 6))
        return '.';
    // Normalization can make a slender curved bracket look like a
    // calibrated 1. Require a sustained bow between separated endpoints.
    if (n == 1 && w >= 6 && w * 2 < h) {
        Line *a = s[0];
        Point first = a->p[0], last = a->p[a->n - 1];
        if (abs(first.y - last.y) * 10 >= 9 * h) {
            int left = 0, right = 0, middle = 0;
            for (int j = 0; j < a->n; j++) {
                Point p = a->p[j];
                if ((p.y - t) * 4 < h || (p.y - t) * 4 > 3 * h)
                    continue;
                middle++;
                left += (p.x - l) * 3 <= w;
                right += (r - p.x) * 3 <= w;
            }
            if (middle >= 3 && left * 4 >= middle * 3 && (imin(first.x, last.x) - l) * 2 >= w)
                return '(';
            if (middle >= 3 && right * 4 >= middle * 3 && (r - imax(first.x, last.x)) * 2 >= w)
                return ')';
        }
    }
    Mask square = {0};
    shape(square, s, n, l, t, r, b);
    int costs[CELLS];
    char match = calibrated(square, costs);
    if (match) {
        if (match >= '0' && match <= '9') {
            for (int i = 0; i < n; i++) {
                int px = 0, py = 0;
                for (int j = 0; j < s[i]->n; j++) {
                    Point p = s[i]->p[j];
                    int u = (p.x - l) * 20 / w, v = (p.y - t) * 20 / h;
                    segment(sample, j ? px : u, j ? py : v, u, v);
                    px = u;
                    py = v;
                }
            }
            // Explicitly saved corrections outrank a conflicting grid
            // prediction only for the same normalized trajectory mask.
            for (int d = 0; d < 10; d++)
                for (int e = 0; e < EXAMPLES; e++)
                    if (!memcmp(sample, personal[d][e], sizeof(Mask)))
                        return '0' + d;
        }
        return match;
    }
    int two = n == 1 && two_with_foot(s[0], l, t, w, h);
    if (n == 1 && w > 3 * h)
        return '-';
    // A straight, sloping stroke may be either a one or a division bar.
    // Keep the ambiguous range for a context check after segmentation.
    if (n == 3) {
        int dots = 0, bar = 0;
        for (int i = 0; i < n; i++) {
            int sw = s[i]->r - s[i]->l, sh = s[i]->b - s[i]->t;
            if (sw * 3 < w && sh * 3 < h)
                dots++;
            if (sw == w && sh * 4 < h && (s[i]->t - t) * 4 >= h && (s[i]->b - t) * 4 <= 3 * h)
                bar++;
        }
        if (dots == 2 && bar)
            return '/';
    }
    if (n == 1) {
        Line *a = s[0];
        Point start = a->p[0], end = a->p[a->n - 1];
        if (w * 3 < h && imax(start.y, end.y) == b && imin(start.y, end.y) - t < h / 3) {
            Point foot = start.y > end.y ? start : end;
            if (foot.x - l > w / 2 || imin(start.y, end.y) - t > h / 8)
                return '1';
        }
        if (abs(start.y - end.y) * 10 >= 9 * h) {
            int dx = start.y < end.y ? start.x - end.x : end.x - start.x;
            if (w * 4 < h * 3 && abs(dx) * 10 < w * 8 && w * 6 >= h) {
                int direction = end.y > start.y ? 1 : -1, prev = start.y, backtrack = 0;
                for (int j = 1; j < a->n; j++) {
                    int y = a->p[j].y;
                    backtrack += imax(0, (prev - y) * direction);
                    prev = y;
                }
                if (!two && backtrack < h / 8 && a->n > 2 && w * 10 < h * 6) {
                    if (imin(start.x, end.x) - l > w / 4)
                        return '(';
                    if (r - imax(start.x, end.x) > w / 4)
                        return ')';
                }
            }
            int deviation = 0;
            for (int j = 1; j < a->n; j++) {
                Point p = a->p[j];
                deviation = imax(deviation, abs((p.x - start.x) * (end.y - start.y) -
                                                (p.y - start.y) * (end.x - start.x)));
            }
            if (w * 6 < h || (dx * 10 >= w * 7 && w * 10 <= h * 9 && deviation <= h * h / 8)) {
                if (dx * 10 < h * 2)
                    return '1';
                if (dx * 10 > h * 4)
                    return '/';
                return '|';
            }
        }
    }
    if (n == 2) {
        for (int i = 0; i < 2; i++) {
            Line *bar = s[i], *stem = s[1 - i];
            int mid = (bar->t + bar->b) / 2 - t;
            if (bar->r - bar->l >= w * 8 / 10 && bar->t - t < h / 4 && (bar->b - t) * 10 > h * 4 &&
                (bar->b - t) * 10 < h * 8 && stem->b - stem->t >= h * 8 / 10 &&
                stem->r - stem->l < w * 3 / 4 && abs(bar->p[0].y - bar->p[bar->n - 1].y) > h / 3)
                return '4';
            if (bar->r - bar->l > 3 * (bar->b - bar->t) &&
                (stem->b - stem->t) > 2 * (stem->r - stem->l) && mid * 4 >= h && mid * 4 <= 3 * h &&
                stem->l >= l && stem->r <= r && stem->l + stem->r - 2 * l > w / 2 &&
                stem->l + stem->r - 2 * l < 3 * w / 2)
                return '+';
        }
    }
    // Normalize across several rightward slants. Distances depend on ink
    // coverage, independent of sampling speed, direction and stroke order.
    int scores[128];
    for (int i = 0; i < 128; i++)
        scores[i] = 100000;
    for (int tilt = 0; tilt <= 4; tilt++) {
        int left = 100000, right = -100000;
        for (int i = 0; i < n; i++)
            for (int j = 0; j < s[i]->n; j++) {
                Point p = s[i]->p[j];
                int x = 10 * p.x + tilt * (p.y - t);
                left = imin(left, x);
                right = imax(right, x);
            }
        Mask ink = {0};
        for (int i = 0; i < n; i++) {
            int x = 0, y = 0;
            for (int j = 0; j < s[i]->n; j++) {
                Point p = s[i]->p[j];
                int u = (10 * p.x + tilt * (p.y - t) - left) * 20 / imax(1, right - left);
                int v = (p.y - t) * 20 / h;
                segment(ink, j ? x : u, j ? y : v, u, v);
                x = u;
                y = v;
            }
        }
        if (!tilt) {
            memcpy(sample, ink, sizeof(Mask));
        }
        for (const Glyph *g = letters; g->label; g++) {
            int c = g->label;
            if ((c == '+' && n == 2) || c == '-' || c == '.' ||
                (n == 1 && (c == '+' || c == '*')) || (n > 1 && (c == '(' || c == ')' || c == '/')))
                continue;
            Mask ref = {0};
            template_mask(ref, g->path);
            int score = distance_to(ink, ref) + distance_to(ref, ink) + tilt * 6;
            scores[c] = imin(scores[c], score);
        }
    }
    // A typical single-stroke 8 returns near its start. An open 3 or 2
    // spans most of the height between endpoints even when written backwards.
    if (n == 1) {
        Point a = s[0]->p[0], z = s[0]->p[s[0]->n - 1];
        if (abs(a.y - z.y) * 4 >= 3 * h) {
            scores['8'] += 550;
            if (imax(a.x, z.x) - l < w / 2 && scores['3'] < 1050)
                scores['3'] = scores['3'] * 3 / 4;
        } else if (abs(a.y - z.y) * 6 < h && abs(a.x - z.x) * 4 < w) {
            scores['3'] += 280;
            scores['2'] += 280;
        }
    }
    if (two && scores['2'] < 1300)
        scores['2'] /= 2;
    // A continuous five needs ink down the left side of its upper half.
    if (n == 1 && scores['3'] < 1000) {
        int leftInk = 0;
        for (int j = 0; j < s[0]->n; j++) {
            Point p = s[0]->p[j];
            if ((p.y - t) * 5 > h && (p.y - t) * 5 < 2 * h && (p.x - l) * 2 < w)
                leftInk++;
        }
        if (!leftInk)
            scores['5'] += 100;
    }
    for (int d = 0; d < 10; d++)
        for (int e = 0; e < EXAMPLES; e++) {
            const unsigned char *ref = personal[d][e];
            if (!memchr(ref, 1, sizeof(Mask)))
                continue;
            int score = distance_to(sample, ref) + distance_to(ref, sample);
            // Only close personal matches influence a decision.
            if (score <= 450)
                scores['0' + d] = imin(scores['0' + d], score * 3 / 4);
        }
    // A near match to a grid cell can break a template tie. Never
    // promote a weak template solely because the other cells are empty.
    for (int d = 0; d < 10; d++) {
        int *score = &scores['0' + d];
        if (costs[d] < 301 && *score <= 1350)
            *score = *score * (700 + costs[d]) / 1000;
    }
    int best = 0, second = 0;
    for (int i = 1; i < 128; i++) {
        if (scores[i] < scores[best]) {
            second = best;
            best = i;
        } else if (scores[i] < scores[second])
            second = i;
    }
    if (!best || scores[best] > 1150 || scores[second] - scores[best] < scores[best] / 10)
        return '?';
    return best;
}

// Use the same local baseline for segmentation and interpretation.
// A low superscript must be shorter and its centre well above midline.
static int raised_box(int top, int bottom, int t, int b) {
    int size = bottom - top, height = b - t;
    return size >= 12 && height * 4 >= size && height * 10 <= 9 * size &&
           t < top + size / 6 && (bottom - b) * 3 >= size &&
           (top + bottom - t - b) * 20 >= size * 7;
}

// A minus level with the cap needs a following raised operand. A
// horizontal stroke at normal operator height stays subtraction.
static int power_sign(Line **lines, int count, int top, int bottom) {
    Line *dash = lines[0];
    int size = bottom - top, width = dash->r - dash->l;
    if (count < 2 || size < 12 || width < 8 || width <= 3 * (dash->b - dash->t) ||
        (dash->b - top) * 3 > size)
        return 0;
    Line *digit = lines[1];
    return digit->l >= dash->r - width / 4 && digit->l - dash->r <= size &&
           raised_box(top, bottom, digit->t, digit->b);
}

static int by_x(const void *a, const void *b) {
    const Line *x = *(Line *const *)a, *y = *(Line *const *)b;
    // A vertical stem and a power can share the same left edge.
    return x->l != y->l ? x->l - y->l : y->b - x->b;
}
typedef struct {
    char text[25];
    int enclosed, groups;
    Mask samples[24];
} Reading;

static void recognize(Ink *ink, int x, int y, int w, int h, Reading *reading) {
    load_digits();
    load_rows();
    char *result = reading->text;
    Line *picked[MAX_LINES];
    int n = 0, k = 0;
    result[0] = 0;
    // Native selection items need not correspond one-to-one to pen contacts.
    // Report a mismatch to the reviewer instead of dropping the earliest ink.
    for (int i = ink->n - 1; i >= 0; i--) {
        Line *s = &ink->lines[i];
        if (!s->n || s->l < x - 20 || s->t < y - 20 || s->r > x + w + 20 || s->b > y + h + 20)
            continue;
        if (s->r - s->l >= w - 8 && s->b - s->t >= h - 8 && w > h * 13 / 10)
            continue;
        int cx = (s->l + s->r) / 2, cy = (s->t + s->b) / 2;
        if (cx < x - 4 || cx > x + w + 4 || cy < y - 4 || cy > y + h + 4)
            continue;
        picked[n++] = s;
    }
    reading->enclosed = n;
    int baseTop = 0, baseBottom = 0, previousRight = 0;
    int exponent = 0, depth = 0;
    qsort(picked, n, sizeof *picked, by_x);
    for (int i = 0; i < n;) {
        if (k == 24) {
            result[0] = 0;
            return;
        }
        int j = i + 1, l = picked[i]->l, r = picked[i]->r, t = picked[i]->t, b = picked[i]->b;
        int size = baseBottom - baseTop;
        while (j < n && picked[j]->l <= r + 1) {
            // Slightly overlapping tall strokes commonly belong to adjacent
            // digits. Keep crossing bars and short secondary strokes together.
            Line *next = picked[j];
            // A raised digit can overlap the base slightly in x.
            if (next->l > (l + r) / 2 &&
                (next->r > r || (next->l - l) * 3 >= 2 * (r - l)) &&
                (raised_box(t, b, next->t, next->b) ||
                 power_sign(picked + j, n - j, t, b)))
                break;
            // Keep the following digit out of a tightly written minus.
            if (!exponent && j == i + 1 && power_sign(picked + i, n - i, baseTop, baseBottom))
                break;
            if (r - l > 3 && next->r - next->l > 3 &&
                (r - next->l) * 4 < imin(r - l, next->r - next->l))
                break;
            r = imax(r, picked[j]->r);
            t = imin(t, picked[j]->t);
            b = imax(b, picked[j]->b);
            j++;
        }
        int raised = l - previousRight <= size && raised_box(baseTop, baseBottom, t, b);
        Mask sample = {0};
        int highSign = !exponent && j == i + 1 && l - previousRight <= size &&
                       power_sign(picked + i, n - i, baseTop, baseBottom);
        int scale = raised || highSign ? imin(h, size / 2) : h;
        char c = symbol(picked + i, j - i, l, t, r, b, scale, sample);
        // A closing parenthesis needs an open group. Keep impossible
        // readings editable instead of guessing a replacement digit.
        if (c == '(')
            depth++;
        else if (c == ')') {
            if (depth)
                depth--;
            else
                c = '?';
        }
        if (raised && c == '|')
            c = '1';
        int digit = c >= '0' && c <= '9';
        // A superscript minus is short, so use its position above the base.
        int raisedMinus = highSign && c == '-';
        if ((raised && (digit || c == '?')) || raisedMinus) {
            if (!exponent) {
                if (k >= 23) {
                    result[0] = 0;
                    reading->groups = 0;
                    return;
                }
                result[k++] = '^'; // Leave a blank training slot for the inferred operator.
            }
            exponent = 1;
        } else {
            // Do not silently concatenate a baseline digit to an exponent.
            if (exponent && (digit || c == '.'))
                c = '?';
            exponent = 0;
            baseTop = t;
            baseBottom = ((c >= '0' && c <= '9') || c == ')' || c == '|') ? b : t;
        }
        previousRight = r;
        reading->groups++;
        memcpy(reading->samples[k], sample, sizeof sample);
        result[k++] = c;
        i = j;
    }
    result[k] = 0;
    for (int i = 0; i < k; i++)
        if (result[i] == '|') {
            // Avoid silently turning a possible division into a multi-digit number.
            result[i] = (i > 0 &&
                         ((result[i - 1] >= '0' && result[i - 1] <= '9') || result[i - 1] == ')') &&
                         i + 1 < k && result[i + 1] >= '0' && result[i + 1] <= '9')
                            ? '?'
                            : '1';
        }
}
