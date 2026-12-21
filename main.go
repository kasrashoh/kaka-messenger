<!DOCTYPE html>
<html dir="rtl" lang="fa">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>پیام‌رسان کاکا</title>
<style>
  body { font-family: Tahoma, sans-serif; max-width: 600px; margin: 20px auto; background: #f5f5f5; color: #333; }
  h2 { text-align: center; }
  input, button { padding: 10px; margin: 4px; border: 1px solid #ccc; border-radius: 6px; font-family: inherit; }
  button { background: #007bff; color: white; border: none; cursor: pointer; }
  button:hover { background: #0056b3; }
  #messages { border: 1px solid #ddd; height: 300px; overflow-y: auto; padding: 10px; background: white; border-radius: 8px; }
  .msg { margin: 8px 0; padding: 8px 12px; background: #e9ecef; border-radius: 12px; direction: rtl; }
  .msg b { color: #007bff; }
  #groups div { margin: 4px 0; padding: 6px; background: #e2e3e5; border-radius: 6px; }
</style>
</head>
<body>
<h2>پیام‌رسان</h2>

<div id="auth">
  <input id="username" placeholder="نام کاربری">
  <input id="password" type="password" placeholder="رمز عبور">
  <button onclick="register()">ثبت‌نام</button>
  <button onclick="login()">ورود</button>
</div>

<div id="app" style="display:none">
  <p>خوش آمدید، <b><span id="me"></span></b></p>
  <hr>
  <h3>پیام خصوصی</h3>
  <input id="to" placeholder="به (نام کاربری)">
  <input id="content" placeholder="متن پیام">
  <button onclick="send()">ارسال</button>
  <button onclick="loadMessages()">بارگذاری پیام‌ها</button>
  <div id="messages"></div>

  <hr>
  <h3>گروه‌ها</h3>
  <input id="groupName" placeholder="نام گروه">
  <button onclick="createGroup()">ساخت گروه</button>
  <button onclick="loadGroups()">لیست گروه‌ها</button>
  <div id="groups"></div>
</div>

<script>
let token = localStorage.getItem("token") || "";
let me = localStorage.getItem("me") || "";

if (token) {
  document.getElementById("auth").style.display = "none";
  document.getElementById("app").style.display = "block";
  document.getElementById("me").innerText = me;
}

async function api(path, method="GET", body=null) {
  const res = await fetch("/api" + path, {
    method,
    headers: { "Content-Type": "application/json", "Authorization": "Bearer " + token },
    body: body ? JSON.stringify(body) : null
  });
  return res.json();
}

async function register() {
  const r = await api("/register", "POST", { username: username.value, password: password.value });
  alert(r.message || r.error);
}

async function login() {
  const r = await api("/login", "POST", { username: username.value, password: password.value });
  if (r.token) {
    token = r.token; me = r.username;
    localStorage.setItem("token", token);
    localStorage.setItem("me", me);
    location.reload();
  } else alert(r.error);
}

async function send() {
  const r = await api("/send", "POST", { to: to.value, toType: "user", content: content.value });
  alert(r.message || r.error);
  loadMessages();
}

async function loadMessages() {
  const list = await api("/messages");
  document.getElementById("messages").innerHTML = list.map(m =>
    `<div class="msg"><b>${m.from}</b> → ${m.to}: ${m.content} <small>(${m.time})</small></div>`
  ).join("");
}

async function createGroup() {
  const r = await api("/groups", "POST", { name: groupName.value });
  alert(r.id ? "گروه ساخته شد: " + r.id : r.error);
}

async function loadGroups() {
  const list = await api("/groups");
  document.getElementById("groups").innerHTML = list.map(g =>
    `<div>${g.name} (شناسه: ${g.id})</div>`
  ).join("");
}
</script>
</body>
</html>
