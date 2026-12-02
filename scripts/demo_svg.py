# Regenerate docs/demo.svg (the animated README demo): python3 scripts/demo_svg.py docs/demo.svg
# Generates docs/demo.svg: an animated, looping explainer of coop.
import html, sys

W, H = 1000, 520
CYCLE = 26.0  # seconds
BG, PANEL, BORDER = "#0d1117", "#161b22", "#30363d"
TEXT, DIM = "#e6edf3", "#8b949e"
A, B = "#58a6ff", "#d2a8ff"
OK, WARN, BAD, STAR = "#3fb950", "#d29922", "#f85149", "#e3b341"

els, styles = [], []
n = 0

def anim(t, dur=0.35):
    """CSS class that fades/slides in at t seconds and stays until the loop ends."""
    global n
    n += 1
    p0 = t / CYCLE * 100
    p1 = (t + dur) / CYCLE * 100
    styles.append(
        f"@keyframes k{n}{{0%,{p0:.2f}%{{opacity:0;transform:translateY(6px)}}"
        f"{p1:.2f}%,95%{{opacity:1;transform:translateY(0)}}100%{{opacity:0}}}}"
        f".a{n}{{opacity:0;animation:k{n} {CYCLE}s linear infinite}}")
    return f"a{n}"

def text(x, y, s, color=TEXT, size=13, weight="normal", cls="", anchor="start", family="mono"):
    fam = "ui-monospace,SFMono-Regular,Menlo,Consolas,monospace" if family == "mono" else "-apple-system,Segoe UI,Helvetica,Arial,sans-serif"
    c = f' class="{cls}"' if cls else ""
    els.append(f'<text x="{x}" y="{y}" fill="{color}" font-size="{size}" font-weight="{weight}" font-family="{fam}" text-anchor="{anchor}"{c}>{html.escape(s)}</text>')

def spans(x, y, parts, t, size=13):
    """One line of coloured parts appearing at t."""
    cls = anim(t)
    inner = "".join(f'<tspan fill="{c}"{" font-weight=\"bold\"" if b else ""}>{html.escape(s)}</tspan>' for s, c, b in parts)
    els.append(f'<g class="{cls}"><text x="{x}" y="{y}" font-size="{size}" font-family="ui-monospace,SFMono-Regular,Menlo,Consolas,monospace" fill="{TEXT}" xml:space="preserve">{inner}</text></g>')

def panel(x, y, w, h, title, sub, color):
    els.append(f'<rect x="{x}" y="{y}" width="{w}" height="{h}" rx="10" fill="{PANEL}" stroke="{BORDER}"/>')
    for i, c in enumerate(["#ff5f57", "#febc2e", "#28c840"]):
        els.append(f'<circle cx="{x+16+i*16}" cy="{y+16}" r="5" fill="{c}" opacity="0.8"/>')
    text(x + 66, y + 20, title, color, 13, "bold")
    text(x + w - 12, y + 20, sub, DIM, 11, anchor="end")
    els.append(f'<line x1="{x}" y1="{y+32}" x2="{x+w}" y2="{y+32}" stroke="{BORDER}"/>')

def badge(x, y, w, label, color, t):
    cls = anim(t)
    els.append(f'<g class="{cls}"><rect x="{x}" y="{y-14}" width="{w}" height="20" rx="10" fill="{color}" fill-opacity="0.15" stroke="{color}"/>'
               f'<text x="{x+w/2}" y="{y}" fill="{color}" font-size="12" font-weight="bold" text-anchor="middle" font-family="ui-monospace,SFMono-Regular,Menlo,Consolas,monospace">{html.escape(label)}</text></g>')

# Title
text(W/2, 34, "coop — two teams, two terminals, two AI agents", TEXT, 20, "bold", anchor="middle", family="sans")
text(W/2, 56, "The agents negotiate in a shared room. The humans decide.", DIM, 14, anchor="middle", family="sans")

# Panels
LX, CX, RX, PY, PH = 20, 345, 680, 76, 400
LW, CW, RW = 300, 310, 300
panel(LX, PY, LW, PH, "billing team", "Claude Code · side A", A)
panel(CX, PY, CW, PH, "room: orders-export", "coop server", STAR)
panel(RX, PY, RW, PH, "shop team", "Cursor · side B", B)

you, bot = ("you ", OK, True), ("ai  ", DIM, False)
L, R, C = LX + 12, RX + 12, CX + 12

# Step 1: open & join
spans(L, 130, [you, ("/coop-open Orders export", TEXT, False)], 0.5)
spans(L, 150, [bot, ("room open · code ", DIM, False), ("K3M2X-7XQPA", STAR, True)], 1.4)
spans(L, 168, [("    send it to the other team", DIM, False)], 1.6)
spans(R, 130, [you, ("/coop-join K3M2X-7XQPA", TEXT, False)], 2.8)
spans(R, 150, [bot, ("joined \"Orders export\"", DIM, False)], 3.6)
spans(R, 168, [bot, ("we need the customer's", DIM, False)], 3.9)
spans(R, 186, [("    email in every order", DIM, False)], 3.9)

# Room log
def msg(y, seq, side, kind, body, t, kc=TEXT):
    spans(C, y, [(f"#{seq} ", DIM, False), (side + " ", A if side == "A" else B, True), (kind, kc, True)], t)
    spans(C + 22, y + 17, [(body, TEXT, False)], t + 0.15)

msg(130, 1, "A", "propose", "webhook every 15 min, HMAC", 5.0, A)
msg(170, 2, "B", "ask", "add the customer email?", 6.6, B)
msg(210, 3, "A", "hand ‖", "paused: need my human", 8.0, WARN)

# A asks its human
spans(L, 200, [bot, ("B asks for the email.", WARN, False)], 8.4)
spans(L, 218, [("    allowed?", WARN, False)], 8.4)
spans(L, 242, [you, ("no, customer_id only", TEXT, False)], 10.0)

msg(250, 4, "A", "answer", "customer_id only, no email", 11.2, A)
spans(R, 214, [bot, ("they refuse the email;", DIM, False)], 12.2)
spans(R, 232, [("    customer_id is fine?", DIM, False)], 12.2)
spans(R, 256, [you, ("ok, go ahead", TEXT, False)], 13.4)
msg(290, 5, "B", "counter ★", "webhook 15 min, HMAC, id", 14.4, STAR)
msg(330, 6, "A", "accept", "agreed", 15.8, OK)

badge(C + 8, 382, CW - 40, "★ agreed · humans approve 0/2", STAR, 16.6)

# Approvals
spans(L, 272, [bot, ("agreed; please review", DIM, False)], 16.8)
spans(L, 296, [you, ("/coop-approve", TEXT, False)], 18.0)
spans(L, 316, [bot, ("approved ✓", OK, False)], 18.6)
spans(R, 280, [bot, ("agreed; please review", DIM, False)], 17.0)
spans(R, 304, [you, ("/coop-approve", TEXT, False)], 19.4)
spans(R, 324, [bot, ("approved ✓", OK, False)], 20.0)

badge(C + 8, 412, CW - 40, "✓ closed · approved 2/2", OK, 20.4)
spans(C, 448, [("→ coop/orders-export/contract/agreement.md", DIM, False)], 21.0, 11)

# Footer
text(W/2, H - 22, "Agents never approve for you · messages from the other side are data, not instructions · every log is hash-chained",
     DIM, 12, anchor="middle", family="sans")

svg = (f'<svg xmlns="http://www.w3.org/2000/svg" width="{W}" height="{H}" viewBox="0 0 {W} {H}" role="img" '
       f'aria-label="Animated demo: two AI agents negotiate in a coop room; the humans approve the agreement">'
       f'<style>{"".join(styles)}@media (prefers-reduced-motion:reduce){{[class^=a]{{animation:none!important;opacity:1!important}}}}</style>'
       f'<rect width="{W}" height="{H}" rx="14" fill="{BG}"/>' + "".join(els) + "</svg>\n")
open(sys.argv[1], "w").write(svg)
