"use strict";

// nelvana web UI -- plain JavaScript
//
// How it works:
//   1. "state" holds everything the page needs to know.
//   2. render() turns "state" into HTML and puts it in <div id="app">.
//   3. Forms and buttons are tagged in the HTML:
//        <form data-submit="login">       -> runs actions.login(form)
//        <button data-action="logout">    -> runs actions.logout(button)
//        <a data-go="register">           -> switches to the register view
//   4. Each action calls the server (api()), updates `state`, calls render().
//
// To add a feature: add a view or a section in the HTML below, give its
// form a data-submit name, then add a function with that name to `actions`.

const app = document.getElementById("app");

const state = {
  user: null,     // { username } when logged in, otherwise null
  view: "login",  // "login" | "register" | "dashboard"
  data: null,     // dashboard data from the server
  form: {},       // values kept in a form after an error (never passwords)
  flash: "",      // green success message
  error: "",      // red error message
};

// Make text safe to put inside HTML. ALWAYS use this for anything that
// comes from the server or a user. Forgetting it creates a security hole.
function esc(s) {
  return String(s ?? "").replace(/[&<>"']/g, (c) => ({
    "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;",
  }[c]));
}

// Returns the parsed JSON, or throws an Error whose
// message is what the server said went wrong.
async function api(method, path, body) {
  const res = await fetch("/web" + path, {
    method,
    credentials: "same-origin",
    headers: {
      "Content-Type": "application/json",
      "X-Requested-With": "nelvana", // required by the server (CSRF guard)
    },
    body: body === undefined ? undefined : JSON.stringify(body),
  });

  let data = {};
  try { data = await res.json(); } catch (_) { /* empty body */ }

  if (!res.ok) {
    const err = new Error(data.error || "request failed (" + res.status + ")");
    err.status = res.status;
    throw err;
  }
  return data;
}

function values(form) {
  return Object.fromEntries(new FormData(form));
}

// ---------- actions (one per form/button) ----------

const actions = {
  async login(form) {
    state.user = await api("POST", "/login", values(form));
    state.form = {};
    await loadDashboard();
  },

  async register(form) {
    const v = values(form);
    if (v.password !== v.password2) throw new Error("passwords do not match");
    delete v.password2;
    state.user = await api("POST", "/register", v);
    state.form = {};
    await loadDashboard();
  },

  async logout() {
    await api("POST", "/logout");
    state.user = null;
    state.data = null;
    state.view = "login";
    render();
  },

  async addKey(form) {
    let text = values(form).public_key;
    const file = form.elements.key_file.files[0];
    if (file) {
      if (file.size > 16384) throw new Error("key file is too large");
      text = await file.text();
    }
    const res = await api("POST", "/keys", { public_key: text });
    state.flash = "key added: " + res.fingerprint;
    await loadDashboard();
  },

  async addContainer(form) {
    const v = values(form);
    await api("POST", "/containers", {
      key_id: Number(v.key_id), name: v.name, image: v.image,
    });
    state.flash = "container created: " + v.name;
    await loadDashboard();
  },

  async delContainer(button) {
    if (!confirm("Delete this container?")) return;
    await api("DELETE", "/containers/" + button.dataset.id);
    state.flash = "container deleted";
    await loadDashboard();
  },
};

async function loadDashboard() {
  state.data = await api("GET", "/dashboard");
  state.view = "dashboard";
  render();
}

// Runs an action and shows any error. All clicks and submits go through here.
async function run(name, el) {
  state.flash = "";
  state.error = "";

  if (el.tagName === "FORM") {
    state.form = values(el);
    delete state.form.password;
    delete state.form.password2;
    delete state.form.public_key;
  }

  try {
    await actions[name](el);
  } catch (err) {
    if (err.status === 401 && state.user) {
      state.user = null;
      state.view = "login";
      state.error = "Session expired. Please log in again.";
    } else {
      state.error = err.message;
    }
    render();
  }
}

// ---------- views (HTML as text) ----------

function header() {
  const who = state.user
    ? `<span class="who">${esc(state.user.username)}@nelvana</span>
       <button class="link" data-action="logout">log out</button>`
    : "";
  return `<header><span class="brand">nelvana</span><div class="nav">${who}</div></header>`;
}

function messages() {
  return (state.flash ? `<p class="ok">${esc(state.flash)}</p>` : "") +
         (state.error ? `<p class="err">${esc(state.error)}</p>` : "");
}

function panel(title, count, body) {
  const n = count === undefined ? "" : `<span class="n">${count}</span>`;
  return `<div class="panel">
    <div class="bar"><i></i><i></i><i></i><span>${esc(title)}</span>${n}</div>
    <div class="body">${body}</div>
  </div>`;
}

function loginView() {
  return `<div class="auth">` + panel("login", undefined, `
    <form data-submit="login">
      <label for="u">username</label>
      <input id="u" name="username" value="${esc(state.form.username)}"
             autocomplete="username" autocapitalize="none" required autofocus>
      <label for="p">password</label>
      <input id="p" name="password" type="password"
             autocomplete="current-password" required>
      <button>log in</button>
    </form>`) +
    `<p class="dim center">No account? <a href="#" data-go="register">Register</a></p></div>`;
}

function registerView() {
  const f = state.form;
  return `<div class="auth">` + panel("register", undefined, `
    <form data-submit="register">
      <label for="u">username</label>
      <input id="u" name="username" value="${esc(f.username)}"
             autocomplete="username" autocapitalize="none" required autofocus>
      <label for="e">email (optional)</label>
      <input id="e" name="email" type="email" value="${esc(f.email)}"
             autocomplete="email">
      <div class="two">
        <div>
          <label for="fn">first name</label>
          <input id="fn" name="first_name" value="${esc(f.first_name)}"
                 autocomplete="given-name">
        </div>
        <div>
          <label for="ln">last name</label>
          <input id="ln" name="last_name" value="${esc(f.last_name)}"
                 autocomplete="family-name">
        </div>
      </div>
      <label for="p">password (10+ characters)</label>
      <input id="p" name="password" type="password" minlength="10"
             maxlength="72" autocomplete="new-password" required>
      <label for="p2">confirm password</label>
      <input id="p2" name="password2" type="password"
             autocomplete="new-password" required>
      <button>create account</button>
    </form>`) +
    `<p class="dim center">Have an account? <a href="#" data-go="login">Log in</a></p></div>`;
}

function dashboardView() {
  const d = state.data;

  const rows = d.containers.map((c) => `
    <div class="row">
      <div>
        <span class="name">${esc(c.name)}</span>
        <span class="tag ${c.active ? "on" : ""}">${c.active ? "active" : "idle"}</span>
        <div class="dim mono">${c.last_started ? "started " + esc(c.last_started) : "never started"}</div>
      </div>
      <div class="mono">${esc(c.image)}</div>
      <div class="mono dim">${esc(c.fingerprint || "no key")}</div>
      <button class="link" data-action="delContainer" data-id="${Number(c.id)}">delete</button>
    </div>`).join("");

  const containers = d.containers.length
    ? rows + `<pre class="term"><b>$</b> ssh container@${esc(d.host)}</pre>`
    : `<p class="dim">No containers yet. Add a key, then create one.</p>`;

  const keys = d.keys.length
    ? d.keys.map((k) => `<div class="row single"><code>${esc(k.fingerprint)}</code></div>`).join("")
    : `<p class="dim">No keys yet.</p>`;

  const newContainer = d.free_keys.length ? `
    <form data-submit="addContainer">
      <label for="k">key</label>
      <select id="k" name="key_id" required>
        ${d.free_keys.map((k) => `<option value="${Number(k.id)}">${esc(k.fingerprint)}</option>`).join("")}
      </select>
      <label for="n">name</label>
      <input id="n" name="name" placeholder="base-1" autocapitalize="none" required>
      <label for="i">image</label>
      <select id="i" name="image">
        ${d.images.map((i) => `<option>${esc(i)}</option>`).join("")}
      </select>
      <button>create container</button>
    </form>`
    : `<p class="dim">Add a key below, or every key already has a container.</p>`;

  const addKey = `
    <form data-submit="addKey">
      <label for="pk">paste public key</label>
      <textarea id="pk" name="public_key" placeholder="ssh-ed25519 AAAA..."
                autocapitalize="none" spellcheck="false"></textarea>
      <label for="kf">or upload a .pub file</label>
      <input id="kf" name="key_file" type="file">
      <button>add key</button>
    </form>`;

  return `
    <h1>Dashboard</h1>
    <p class="sub">// ${d.containers.length} container(s) · ${d.keys.length} key(s)</p>
    <div class="grid">
      <section>
        ${panel("containers", d.containers.length, containers)}
        ${panel("ssh keys", d.keys.length, keys)}
      </section>
      <aside>
        ${panel("new container", undefined, newContainer)}
        ${panel("add key", undefined, addKey)}
      </aside>
    </div>`;
}

function render() {
  let body;
  if (state.view === "dashboard" && state.data) body = dashboardView();
  else if (state.view === "register") body = registerView();
  else body = loginView();

  app.innerHTML = header() + `<main>${messages()}${body}</main>`;

  const first = app.querySelector("[autofocus]");
  if (first) first.focus();
  if (state.flash || state.error) window.scrollTo(0, 0);
}

// ---------- wiring ----------

app.addEventListener("submit", (e) => {
  e.preventDefault();
  run(e.target.dataset.submit, e.target);
});

app.addEventListener("click", (e) => {
  const el = e.target.closest("[data-action],[data-go]");
  if (!el) return;
  e.preventDefault();
  if (el.dataset.go) {
    state.view = el.dataset.go;
    state.error = "";
    state.flash = "";
    state.form = {};
    render();
  } else {
    run(el.dataset.action, el);
  }
});

// On page load: are we already logged in?
(async function start() {
  try {
    state.user = await api("GET", "/me");
    await loadDashboard();
  } catch (_) {
    state.user = null;
    state.view = "login";
    render();
  }
})();

