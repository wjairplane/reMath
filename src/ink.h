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

static char symbol(Line **s, int n, int l, int t, int r, int b, int height) {
    int w = imax(1, r - l), h = imax(1, b - t);
    if (imax(w, h) < imax(8, height / 6))
        return '.';
    if (w > 3 * h)
        return '-';
    if (h > 3 * w)
        return '1';
    Mask ink = {0};
    int horizontal = 0, vertical = 0;
    for (int i = 0; i < n; i++) {
        Line *a = s[i];
        if ((a->r - a->l) > 3 * (a->b - a->t))
            horizontal++;
        if ((a->b - a->t) > 3 * (a->r - a->l))
            vertical++;
        int x = 0, y = 0;
        for (int j = 0; j < a->n; j++) {
            int u = (a->p[j].x - l) * 20 / w, v = (a->p[j].y - t) * 20 / h;
            segment(ink, j ? x : u, j ? y : v, u, v);
            x = u;
            y = v;
        }
    }
    if (n == 2 && horizontal && vertical)
        return '+';
    int best = 100000;
    char label = '?';
    for (const Glyph *g = letters; g->label; g++) {
        if (g->label == '-' || g->label == '.')
            continue;
        Mask ref = {0};
        template_mask(ref, g->path);
        int score = distance_to(ink, ref) + distance_to(ref, ink);
        if (score < best) {
            best = score;
            label = g->label;
        }
    }
    return best > 2100 ? '?' : label;
}

static int by_x(const void *a, const void *b) {
    return (*(Line *const *)a)->l - (*(Line *const *)b)->l;
}
static void recognize(Ink *ink, int x, int y, int w, int h, int count, char result[25]) {
    Line *picked[MAX_LINES];
    int n = 0, k = 0;
    result[0] = 0;
    // Prefer recent enclosed strokes. Ignore the enclosing lasso and toolbar taps.
    for (int i = ink->n - 1; i >= 0; i--) {
        Line *s = &ink->lines[i];
        if (!s->n || s->l < x - 20 || s->t < y - 20 || s->r > x + w + 20 || s->b > y + h + 20)
            continue;
        if (s->r - s->l >= w - 8 && s->b - s->t >= h - 8 && w > h * 13 / 10)
            continue;
        picked[n++] = s;
        if (count > 0 && n == count)
            break;
    }
    qsort(picked, n, sizeof *picked, by_x);
    for (int i = 0; i < n;) {
        if (k == 24) {
            result[0] = 0;
            return;
        }
        int j = i + 1, l = picked[i]->l, r = picked[i]->r, t = picked[i]->t, b = picked[i]->b;
        while (j < n && picked[j]->l <= r + 1) {
            r = imax(r, picked[j]->r);
            t = imin(t, picked[j]->t);
            b = imax(b, picked[j]->b);
            j++;
        }
        result[k++] = symbol(picked + i, j - i, l, t, r, b, h);
        i = j;
    }
    result[k] = 0;
}
