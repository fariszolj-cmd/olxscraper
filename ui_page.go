package main

// uiPage je HTML stranica za lokalno web sučelje.
const uiPage = `<!DOCTYPE html>
<html lang="bs">
<head>
<meta charset="utf-8">
<title>OLXbaSurfer</title>
<style>
body{font-family:system-ui,sans-serif;max-width:1000px;margin:24px auto;padding:0 16px;color:#222}
h1{font-size:22px}
fieldset{border:1px solid #ccc;border-radius:6px;margin:12px 0;padding:12px}
legend{font-weight:600;padding:0 6px}
label{display:block;margin:6px 0}
input[type=text],input[type=number]{padding:6px;width:220px}
.row{display:flex;gap:12px;flex-wrap:wrap}
.row label{display:flex;flex-direction:column;margin:0}
button{padding:8px 16px;margin-right:8px;cursor:pointer}
button:disabled{opacity:.5;cursor:wait}
table{border-collapse:collapse;width:100%;margin-top:12px}
th,td{border-bottom:1px solid #ddd;padding:6px;text-align:left;font-size:14px;vertical-align:top}
#status{margin:10px 0;font-weight:600}
.err{color:#b00020}
</style>
</head>
<body>
<h1>OLXbaSurfer</h1>

<fieldset><legend>Pretraga</legend>
<label>Upit<input type="text" id="query" style="width:100%"></label>
<label>Interval automatske pretrage (sati)<input type="number" id="interval_hours" min="1"></label>
</fieldset>

<fieldset><legend>Motor, pogon, karoserija</legend>
<label><input type="checkbox" id="diesel"> Dizel</label>
<label><input type="checkbox" id="awd"> Pogon na sva 4 točka</label>
<label><input type="checkbox" id="sedan"> Isključi karavane (samo limuzine)</label>
<label><input type="checkbox" id="sunroof"> Šiber ili panoramski krov</label>
</fieldset>

<fieldset><legend>Cijena i godište (0 = bez ograničenja)</legend>
<div class="row">
<label>Cijena od (KM)<input type="number" id="price_min" min="0"></label>
<label>Cijena do (KM)<input type="number" id="price_max" min="0"></label>
<label>Godište od<input type="number" id="year_min" min="0"></label>
<label>Godište do<input type="number" id="year_max" min="0"></label>
</div>
</fieldset>

<fieldset><legend>Riječi u oglasu</legend>
<label>Mora sadržavati (odvojeno zarezom)<input type="text" id="must_include" style="width:100%"></label>
<label>Ne smije sadržavati (odvojeno zarezom)<input type="text" id="must_not_include" style="width:100%"></label>
</fieldset>

<button id="save">Sačuvaj</button>
<button id="run">Pokreni pretragu</button>
<div id="status"></div>
<table id="results"></table>

<script>
var current = {};
var checks = ["diesel", "awd", "sedan", "sunroof"];
var numbers = ["price_min", "price_max", "year_min", "year_max"];

function $(id) { return document.getElementById(id); }

function setStatus(msg, isErr) {
  $("status").textContent = msg;
  $("status").className = isErr ? "err" : "";
}

function esc(s) {
  return String(s).replace(/[&<>"']/g, function (c) {
    return { "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c];
  });
}

function splitList(s) {
  return s.split(",").map(function (x) { return x.trim(); }).filter(Boolean);
}

function fill(cfg) {
  var f = cfg.filters || {};
  $("query").value = cfg.query || "";
  $("interval_hours").value = cfg.interval_hours || 1;
  checks.forEach(function (k) { $(k).checked = !!f[k]; });
  numbers.forEach(function (k) { $(k).value = f[k] || 0; });
  $("must_include").value = (f.must_include || []).join(", ");
  $("must_not_include").value = (f.must_not_include || []).join(", ");
}

// collect uzima vrijednosti iz forme, a SMTP podatke zadržava iz config.json.
function collect() {
  var c = JSON.parse(JSON.stringify(current));
  c.query = $("query").value.trim();
  c.interval_hours = parseInt($("interval_hours").value, 10) || 1;
  c.filters = c.filters || {};
  checks.forEach(function (k) { c.filters[k] = $(k).checked; });
  numbers.forEach(function (k) { c.filters[k] = parseFloat($(k).value) || 0; });
  c.filters.must_include = splitList($("must_include").value);
  c.filters.must_not_include = splitList($("must_not_include").value);
  return c;
}

function loadConfig() {
  fetch("/api/config")
    .then(function (r) { return r.json(); })
    .then(function (cfg) {
      current = cfg;
      fill(cfg);
      setStatus("Postavke učitane.", false);
    })
    .catch(function (e) { setStatus("Ne mogu učitati config: " + e, true); });
}

$("save").onclick = function () {
  var body = collect();
  fetch("/api/config", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body)
  })
    .then(function (r) {
      if (!r.ok) throw new Error("HTTP " + r.status);
      current = body;
      setStatus("Sačuvano u config.json.", false);
    })
    .catch(function (e) { setStatus("Greška pri snimanju: " + e, true); });
};

$("run").onclick = function () {
  var body = collect();
  if (!body.query) { setStatus("Upiši upit za pretragu.", true); return; }

  $("run").disabled = true;
  setStatus("Pretraga u toku, može potrajati minutu...", false);
  $("results").innerHTML = "";

  fetch("/api/search", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body)
  })
    .then(function (r) { return r.json(); })
    .then(function (data) {
      if (data.error) {
        setStatus("Pretraga nije uspjela: " + data.error, true);
        return;
      }
      setStatus("Oglasa za upit: " + data.total + ", nakon filtera: " + data.matches.length, false);
      if (data.matches.length === 0) return;
      var html = "<tr><th>Cijena</th><th>Naziv</th><th>Kategorija</th><th></th></tr>";
      data.matches.forEach(function (m) {
        html += "<tr><td>" + esc(m.price) + "</td><td>" + esc(m.name) + "</td><td>" +
          esc(m.category) + "</td><td><a href=\"" + esc(m.link) +
          "\" target=\"_blank\" rel=\"noopener\">otvori</a></td></tr>";
      });
      $("results").innerHTML = html;
    })
    .catch(function (e) { setStatus("Greška: " + e, true); })
    .finally(function () { $("run").disabled = false; });
};

loadConfig();
</script>
</body>
</html>
`
