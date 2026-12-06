// Headless browser driver for the docker-test harness. Run it through ../ui.sh.
//
// Every run writes PNGs and report.json to /out (docker-test/data/screenshots).
// The report lists, per page, console errors, uncaught page errors, alert()/
// confirm() dialogs (an XSS payload firing shows up here) and failed requests.

const { chromium } = require("playwright");
const fs = require("fs");
const path = require("path");

const WR = (process.env.WR_BASE || "http://wrapperr:8282").replace(/\/$/, "");
const MOCKP = (process.env.MOCKP_BASE || "http://mock-plex:8080").replace(/\/$/, "");
const PLEX_PUBLIC = (process.env.PLEX_PUBLIC_URL || "").replace(/\/$/, "");
const PLEX_AUTH = process.env.WR_PLEX_AUTH === "true";
const OUT = "/out";
const ADMIN = { admin_username: "admin", admin_password: "Password123" };

const ADMIN_PAGES = ["/admin", "/admin/tautulli", "/admin/settings", "/admin/customization", "/admin/caching", "/admin/logs", "/admin/users"];

const HELP = `usage: ui.sh [command] [args] [options]

commands:
  tour                 (default) front page, wrapped page (desktop + mobile),
                       share link page and every admin page
  check                same as tour, but exits 1 on JS errors, dialogs or HTTP 5xx
  wrapped <user>       wrapped page for one user (username or email; default kari)
  page <path>          any path, e.g. "/", "/admin/users", "/?hash=<id>"
  help

options:
  --admin              log in as the seeded admin first (page command)
  --mobile             390x844 viewport
  --viewport WxH       custom viewport, e.g. 1280x720
  --name <file>        output file name without .png
  --no-full            viewport-only screenshot instead of the full page
  --strict             exit 1 on problems (implied by "check")
`;

function parseArgs(argv) {
  const opts = { _: [], full: true };
  for (let i = 0; i < argv.length; i++) {
    const a = argv[i];
    if (a === "--admin") opts.admin = true;
    else if (a === "--mobile") opts.viewport = "390x844";
    else if (a === "--viewport") opts.viewport = argv[++i];
    else if (a === "--name") opts.name = argv[++i];
    else if (a === "--no-full") opts.full = false;
    else if (a === "--strict") opts.strict = true;
    else if (a === "-h" || a === "--help") opts._.unshift("help");
    else opts._.push(a);
  }
  return opts;
}

function viewportOf(spec) {
  const [width, height] = (spec || "1440x900").split("x").map(Number);
  return { width, height };
}

function slug(s) {
  return s.replace(/^\/+/, "").replace(/[^a-zA-Z0-9]+/g, "-").replace(/^-|-$/g, "") || "frontpage";
}

async function api(route, body, token) {
  const res = await fetch(`${WR}/api/${route}`, {
    method: "POST",
    headers: { "Content-Type": "application/json", ...(token ? { Authorization: token } : {}) },
    body: JSON.stringify(body || {}),
  });
  return res.json();
}

// Logs in as admin and returns the session JWT from the HttpOnly cookie the
// server sets (the login body no longer carries it).
async function adminToken() {
  const res = await fetch(`${WR}/api/login/admin`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(ADMIN),
  });
  const cookie = res.headers.getSetCookie().find((c) => c.startsWith("wrapperr-admin=") && !c.startsWith("wrapperr-admin=;"));
  if (!cookie) throw new Error("admin login failed: " + JSON.stringify(await res.json()));
  return cookie.split(";")[0].slice("wrapperr-admin=".length);
}

const report = { base: WR, plex_auth: PLEX_AUTH, started: new Date().toISOString(), pages: [] };

// Wraps a page so every problem it reports is captured under one entry.
function instrument(page, entry) {
  page.on("console", (msg) => {
    if (msg.type() === "error") entry.console_errors.push(msg.text());
  });
  page.on("pageerror", (err) => entry.page_errors.push(String(err.message || err)));
  page.on("dialog", async (d) => {
    entry.dialogs.push(`${d.type()}: ${d.message()}`);
    await d.dismiss().catch(() => {});
  });
  page.on("response", (res) => {
    if (res.status() >= 400) entry.failed_requests.push(`${res.status()} ${res.request().method()} ${res.url()}`);
  });
  page.on("requestfailed", (req) => {
    entry.failed_requests.push(`FAILED ${req.method()} ${req.url()} (${req.failure()?.errorText})`);
  });
}

async function newContext(browser, opts) {
  const context = await browser.newContext({ viewport: viewportOf(opts.viewport), deviceScaleFactor: 1 });
  // Wrapperr advertises the mock plex.tv at a host URL (e.g. localhost:8183)
  // that this container cannot reach; send those requests to the mock directly.
  if (PLEX_PUBLIC) {
    await context.route((url) => url.href.startsWith(PLEX_PUBLIC), async (route) => {
      const url = route.request().url().replace(PLEX_PUBLIC, MOCKP);
      const response = await route.fetch({ url });
      await route.fulfill({ response });
    });
  }
  return context;
}

async function setAdminCookie(context) {
  const token = await adminToken();
  await context.addCookies([{ name: "wrapperr-admin", value: token, url: WR, httpOnly: true, sameSite: "Strict" }]);
}

async function settle(page) {
  await page.waitForLoadState("networkidle", { timeout: 15000 }).catch(() => {});
  // The front page hides its loading overlay after a fixed one-second delay.
  await page.waitForFunction(() => {
    const el = document.getElementById("loading");
    return !el || getComputedStyle(el).display === "none";
  }, null, { timeout: 5000 }).catch(() => {});
}

// Scroll through the page so lazy posters load, then return to the top.
async function scrollThrough(page) {
  await page.evaluate(async () => {
    const step = window.innerHeight * 0.8;
    for (let y = 0; y < document.body.scrollHeight; y += step) {
      window.scrollTo(0, y);
      await new Promise((r) => setTimeout(r, 120));
    }
    window.scrollTo(0, 0);
  });
  await page.waitForLoadState("networkidle", { timeout: 15000 }).catch(() => {});
  await page.waitForTimeout(500);
}

// Full-page shots of the wrapped page run to 10-20k px, which is unreadable
// once an image viewer (or a model) scales it down. Tall pages therefore also
// get viewport-sized tiles in <name>-tiles/NN.png, read top to bottom.
// Each tile is taken after really scrolling there, so scroll-driven styling
// (the wrapped page's section background colours) shows as a user sees it.
// The last tile is aligned to the bottom of the page, so it can overlap the one
// before it.
const MAX_TILES = 40;
// The wrapped page fades its background over 1s when the section changes.
const SCROLL_SETTLE_MS = 1100;

async function capture(page, entry, opts) {
  const file = path.join(OUT, `${entry.name}.png`);
  const full = opts.full !== false;
  await page.screenshot({ path: file, fullPage: full });
  entry.screenshot = `data/screenshots/${entry.name}.png`;
  entry.title = await page.title();
  entry.url = page.url();

  const tileDir = path.join(OUT, `${entry.name}-tiles`);
  fs.rmSync(tileDir, { recursive: true, force: true });
  if (!full) return;
  const { width, height } = page.viewportSize();
  const total = await page.evaluate(() => document.documentElement.scrollHeight);
  if (total <= height * 1.5) return;
  fs.mkdirSync(tileDir, { recursive: true });
  entry.tiles = [];
  const scrollStyled = await page.evaluate(() => /(^| )color-/.test(document.body.className));
  for (let i = 0, y = 0; y < total && i < MAX_TILES; i++, y += height) {
    const name = `${String(i + 1).padStart(2, "0")}.png`;
    await page.evaluate((top) => window.scrollTo(0, top), y);
    await page.waitForTimeout(scrollStyled ? SCROLL_SETTLE_MS : 150);
    await page.screenshot({ path: path.join(tileDir, name) });
    entry.tiles.push(`data/screenshots/${entry.name}-tiles/${name}`);
  }
  await page.evaluate(() => window.scrollTo(0, 0));
}

async function run(browser, name, opts, fn) {
  const entry = { name, console_errors: [], page_errors: [], dialogs: [], failed_requests: [], notes: [] };
  report.pages.push(entry);
  const context = await newContext(browser, opts);
  try {
    if (opts.admin) await setAdminCookie(context);
    const page = await context.newPage();
    instrument(page, entry);
    await fn(page, entry, context);
    // Session cookies are HttpOnly: page scripts must never see them.
    const readable = await page.evaluate(() => document.cookie).catch(() => "");
    if (readable.includes("wrapperr-")) entry.page_errors.push("session cookie readable by scripts: " + readable.slice(0, 80));
    await capture(page, entry, opts);
  } catch (err) {
    entry.error = String(err.message || err).split("\n")[0];
    // Grab whatever is on screen to make the failure debuggable.
    const page = context.pages()[0];
    if (page) await capture(page, entry, opts).catch(() => {});
  } finally {
    await context.close();
  }
  return entry;
}

async function plexLogin(page, context, user, entry) {
  await page.waitForSelector("#plex_login_button:not([disabled])", { timeout: 15000 });
  const [popup] = await Promise.all([context.waitForEvent("page"), page.click("#plex_login_button")]);
  instrument(popup, entry);
  await popup.waitForSelector(`button[data-user="${user}"]`, { timeout: 15000 });
  await popup.click(`button[data-user="${user}"]`);
  // The popup forwards to Wrapperr's ?close_me=true, which closes it; the
  // opener then trades the PIN for a session and reloads.
  await popup.waitForEvent("close", { timeout: 20000 }).catch(() => popup.close());
  await page.waitForLoadState("load");
  await page.waitForSelector("button#search_wrapped_button:not([disabled])", { state: "visible", timeout: 20000 });
}

async function openWrapped(page, context, user, entry) {
  await page.goto(WR + "/");
  await settle(page);
  if (PLEX_AUTH) {
    await plexLogin(page, context, user, entry);
    await settle(page);
  } else {
    await page.waitForSelector("#plex_identity", { state: "visible", timeout: 15000 });
    await page.fill("#plex_identity", user);
  }
  await page.click("button#search_wrapped_button");
  // Either the statistics render (the search box is hidden) or an error shows.
  await page.waitForFunction(() => {
    const login = document.getElementById("login_content");
    const err = document.getElementById("results_error");
    return (login && getComputedStyle(login).display === "none") || (err && err.textContent.trim() !== "");
  }, null, { timeout: 120000 });
  const error = await page.$eval("#results_error", (el) => el.textContent.trim()).catch(() => "");
  if (error) entry.notes.push("results_error: " + error);
  await scrollThrough(page);
}

async function shareLinkHash(user) {
  if (PLEX_AUTH) return null; // needs a Plex session; covered by smoke.sh
  const stats = await api("get/statistics", { plex_identity: user });
  if (!stats.user) return null;
  const link = await api("create/share-link", { data: { user: { id: stats.user.id, name: stats.user.name } } });
  return typeof link.data === "string" ? link.data : null;
}

async function tour(browser, opts) {
  await run(browser, "frontpage", opts, async (page) => {
    await page.goto(WR + "/");
    await settle(page);
  });
  await run(browser, "wrapped-kari", opts, (page, entry, ctx) => openWrapped(page, ctx, "kari", entry));
  await run(browser, "wrapped-kari-mobile", { ...opts, viewport: "390x844" }, (page, entry, ctx) => openWrapped(page, ctx, "kari", entry));
  await run(browser, "wrapped-quiet", opts, (page, entry, ctx) => openWrapped(page, ctx, "quiet", entry));

  const hash = await shareLinkHash("astrid").catch(() => null);
  if (hash) {
    await run(browser, "share-link-astrid", opts, async (page) => {
      await page.goto(`${WR}/?hash=${hash}`);
      await settle(page);
      await page.waitForFunction(() => getComputedStyle(document.getElementById("login_content")).display === "none", null, { timeout: 30000 }).catch(() => {});
      await scrollThrough(page);
    });
  }

  for (const p of ADMIN_PAGES) {
    await run(browser, slug(p), { ...opts, admin: true }, async (page) => {
      await page.goto(WR + p);
      await settle(page);
      await page.waitForTimeout(500);
    });
  }
}

function problemsOf(entry) {
  // net::ERR_ABORTED is a request cut short by navigation or a closing popup
  // (e.g. the Plex login window); it stays in report.json but is not a problem.
  const serverErrors = entry.failed_requests.filter((r) => /^5\d\d |^FAILED /.test(r) && !r.includes("net::ERR_ABORTED"));
  return [
    ...(entry.error ? ["error: " + entry.error] : []),
    ...entry.page_errors.map((e) => "page error: " + e),
    ...entry.dialogs.map((d) => "dialog: " + d),
    ...entry.console_errors.map((e) => "console: " + e),
    ...serverErrors.map((r) => "request: " + r),
  ];
}

async function main() {
  const opts = parseArgs(process.argv.slice(2));
  const cmd = opts._[0] || "tour";
  if (cmd === "help") {
    process.stdout.write(HELP);
    return 0;
  }
  if (cmd === "check") opts.strict = true;

  fs.mkdirSync(OUT, { recursive: true });
  const browser = await chromium.launch();
  try {
    if (cmd === "tour" || cmd === "check") {
      await tour(browser, opts);
    } else if (cmd === "wrapped") {
      const user = opts._[1] || "kari";
      await run(browser, opts.name || `wrapped-${slug(user)}${opts.viewport ? "-" + slug(opts.viewport) : ""}`, opts, (page, entry, ctx) => openWrapped(page, ctx, user, entry));
    } else if (cmd === "page") {
      const p = opts._[1] || "/";
      await run(browser, opts.name || slug(p), opts, async (page) => {
        await page.goto(WR + (p.startsWith("/") ? p : "/" + p));
        await settle(page);
        await page.waitForTimeout(500);
      });
    } else {
      process.stderr.write(`unknown command "${cmd}"\n\n${HELP}`);
      return 2;
    }
  } finally {
    await browser.close();
  }

  report.finished = new Date().toISOString();
  fs.writeFileSync(path.join(OUT, "report.json"), JSON.stringify(report, null, 2));

  let problemCount = 0;
  for (const entry of report.pages) {
    const problems = problemsOf(entry);
    problemCount += problems.length;
    const tiles = entry.tiles ? `  (+${entry.tiles.length} tiles in ${entry.name}-tiles/)` : "";
    console.log(`${problems.length ? "WARN" : "OK  "}  ${entry.screenshot || "(no screenshot)"}${tiles}`);
    for (const n of entry.notes) console.log(`        note: ${n}`);
    for (const p of problems) console.log(`        ${p}`);
  }
  console.log(`\nreport: data/screenshots/report.json (${report.pages.length} page(s), ${problemCount} problem(s))`);
  return opts.strict && problemCount > 0 ? 1 : 0;
}

main().then((code) => process.exit(code), (err) => {
  console.error(err);
  process.exit(1);
});
