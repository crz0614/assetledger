const I18N = {
  en: {
    eyebrow: "Offline compliance desk",
    lede: "Audit fonts, images, remote font CDNs, and dependency licenses in a delivery package. Export a white-label bilingual certificate.",
    scanTitle: "Scan a delivery",
    brand: "Brand",
    client: "Client",
    target: "Local directory, ZIP path, or live URL",
    upload: "Or drop a ZIP archive",
    noFile: "No file selected",
    clearZip: "Clear ZIP",
    strict: "Strict mode (unknown sources fail)",
    scanBtn: "Run audit",
    idle: "Ready. Choose a package to audit.",
    loading: "Scanning package…",
    results: "Findings",
    openCert: "Open certificate",
    dlJson: "JSON",
    dlMd: "Markdown",
    print: "Print / PDF",
    all: "All",
    bucketNo: "No redistribution",
    bucketUnk: "Source unknown",
    bucketAttr: "Attribution required",
    bucketOk: "Commercial OK",
    ledgerTitle: "Rights ledger",
    ledgerHelp: "Approve a cleared file by SHA-256. Later scans treat the recorded license as authoritative.",
    approve: "Approve file",
    empty: "Scan completed with no findings.",
    fail: "Scan failed.",
    needTarget: "Provide a path, URL, or ZIP.",
    zipWins: "A ZIP is selected, so the path/URL field will be ignored.",
    scanComplete: "Scan complete",
    approved: "File approved and written to the ledger.",
    notFound: "Target not found. Check the local path, ZIP file, or URL and try again.",
    verdict_fail: "FAIL — redistribution blocked",
    verdict_review: "REVIEW — unknown sources remain",
    verdict_pass: "PASS — commercial delivery OK",
    verdict_pass_with_attribution: "PASS WITH ATTRIBUTION",
  },
  zh: {
    eyebrow: "离线合规工作台",
    lede: "审计交付包中的字体、图片、远程字体 CDN 与依赖许可，并导出可白标的双语合规证书。",
    scanTitle: "扫描交付包",
    brand: "品牌",
    client: "客户",
    target: "本地目录、ZIP 路径或在线 URL",
    upload: "或拖入 ZIP 压缩包",
    noFile: "未选择文件",
    clearZip: "清除 ZIP",
    strict: "严格模式（来源不明视为不通过）",
    scanBtn: "开始审计",
    idle: "就绪。请选择要审计的交付包。",
    loading: "正在扫描…",
    results: "审计发现",
    openCert: "打开证书",
    dlJson: "JSON",
    dlMd: "Markdown",
    print: "打印 / PDF",
    all: "全部",
    bucketNo: "禁止再分发",
    bucketUnk: "来源不明",
    bucketAttr: "需署名",
    bucketOk: "可商用",
    ledgerTitle: "权利账本",
    ledgerHelp: "按 SHA-256 批准已清权文件。之后的扫描以账本许可为准。",
    approve: "批准文件",
    empty: "扫描完成，没有发现项。",
    fail: "扫描失败。",
    needTarget: "请提供路径、URL 或 ZIP。",
    zipWins: "已选择 ZIP，路径/URL 将被忽略。",
    scanComplete: "扫描完成",
    approved: "文件已批准并写入权利账本。",
    notFound: "未找到目标。请检查本地路径、ZIP 或 URL 后重试。",
    verdict_fail: "不通过 — 存在禁止再分发资产",
    verdict_review: "复核 — 仍有来源不明资产",
    verdict_pass: "通过 — 可商业交付",
    verdict_pass_with_attribution: "通过（需署名）",
  },
};

let lang = "bilingual";
let current = null;
let filter = "all";
let statusKey = "idle";
let statusKind = "idle";
let statusExtra = "";
let statusVerdict = "";
let statusErrorKey = "";

const $ = (id) => document.getElementById(id);

function t(key) {
  if (lang === "zh") return I18N.zh[key] || key;
  if (lang === "en") return I18N.en[key] || key;
  const a = I18N.en[key] || key;
  const b = I18N.zh[key] || key;
  return a === b ? a : a + " / " + b;
}

function applyI18n() {
  document.querySelectorAll("[data-i18n]").forEach((el) => {
    el.textContent = t(el.getAttribute("data-i18n"));
  });
  renderStatus();
  if (current) {
    $("verdict-label").textContent = verdictText(current.report.verdict);
    renderCounts(current.report.counts);
    renderFindings();
    refreshCertificate();
  }
}

function verdictText(v) {
  return t("verdict_" + v) || v;
}

function setStatus(kind, key, extra, verdict, errorKey) {
  statusKind = kind;
  statusKey = key;
  statusExtra = extra || "";
  statusVerdict = verdict || "";
  statusErrorKey = errorKey || "";
  renderStatus();
}

function renderStatus() {
  const el = $("status");
  el.className = "status " + statusKind;
  let extra = statusExtra;
  if (statusVerdict) extra = verdictText(statusVerdict);
  if (statusErrorKey) extra = t(statusErrorKey);
  el.textContent = t(statusKey) + (extra ? " " + extra : "");
}

function friendlyError(msg) {
  if (!msg) return t("fail");
  if (/target not found/i.test(msg) || /no such file/i.test(msg)) return t("notFound");
  return msg;
}

function titleOf(f) {
  if (lang === "zh") return f.title_zh || f.title;
  if (lang === "en") return f.title;
  return f.title_zh && f.title_zh !== f.title ? f.title + " / " + f.title_zh : f.title;
}

function remOf(f) {
  if (lang === "zh") return f.remediation_zh || f.remediation;
  if (lang === "en") return f.remediation;
  return f.remediation_zh ? f.remediation + " / " + f.remediation_zh : f.remediation;
}

function bucketLabel(bucket) {
  const map = {
    commercial_ok: "bucketOk",
    attribution_required: "bucketAttr",
    no_redistribution: "bucketNo",
    source_unknown: "bucketUnk",
  };
  return t(map[bucket] || bucket);
}

function renderCounts(c) {
  const items = [
    ["commercial_ok", c.commercial_ok],
    ["attribution_required", c.attribution_required],
    ["no_redistribution", c.no_redistribution],
    ["source_unknown", c.source_unknown],
  ];
  $("counts").innerHTML = items.map(([k, n]) => `<div class="count"><span>${bucketLabel(k)}</span><strong>${n}</strong></div>`).join("");
}

function renderFindings() {
  if (!current) return;
  const findings = current.report.findings || [];
  const shown = findings.filter((f) => {
    if (filter === "all") return true;
    if (filter === "gdpr") return !!f.gdpr;
    return f.bucket === filter;
  });
  if (!findings.length) {
    $("findings").innerHTML = `<p class="muted">${t("empty")}</p>`;
    return;
  }
  $("findings").innerHTML = shown.map((f) => `
    <article class="finding">
      <h3>${escapeHtml(titleOf(f))}</h3>
      <p class="meta"><span class="pill ${f.bucket}">${escapeHtml(bucketLabel(f.bucket))}</span>${f.gdpr ? '<span class="pill source_unknown">GDPR</span>' : ""}${escapeHtml(f.path || "")}</p>
      <p>${escapeHtml(remOf(f) || "")}</p>
    </article>
  `).join("") || `<p class="muted">${t("empty")}</p>`;
}

function escapeHtml(s) {
  return String(s).replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));
}

function reportURL(kind) {
  if (!current) return "#";
  return "/api/report/" + current.id + "/" + kind + "?lang=" + encodeURIComponent(lang);
}

function refreshCertificate() {
  if (!current) return;
  $("dl-html").href = reportURL("html");
  $("dl-json").href = reportURL("json");
  $("dl-md").href = reportURL("md");
  const frame = $("cert-frame");
  frame.hidden = false;
  frame.src = reportURL("html");
}

async function refreshLedger() {
  try {
    const res = await fetch("/api/ledger");
    const data = await res.json();
    $("ledger-view").textContent = JSON.stringify(data, null, 2);
  } catch (err) {
    $("ledger-view").textContent = String(err);
  }
}

document.querySelectorAll(".lang-switch button").forEach((btn) => {
  btn.addEventListener("click", () => {
    lang = btn.dataset.lang;
    document.querySelectorAll(".lang-switch button").forEach((b) => b.classList.toggle("active", b === btn));
    applyI18n();
  });
});

$("zip").addEventListener("change", () => {
  const file = $("zip").files[0];
  $("zip-name").textContent = file ? file.name : t("noFile");
  $("clear-zip").hidden = !file;
  if (file && $("target").value.trim()) setStatus("idle", "zipWins");
});

$("clear-zip").addEventListener("click", () => {
  $("zip").value = "";
  $("zip-name").textContent = t("noFile");
  $("clear-zip").hidden = true;
  if (current) setStatus("success", "scanComplete", "", current.report.verdict);
  else setStatus("idle", "idle");
});

$("scan-form").addEventListener("submit", async (ev) => {
  ev.preventDefault();
  $("scan-btn").disabled = true;
  setStatus("loading", "loading");
  $("results").hidden = true;
  try {
    const fd = new FormData();
    fd.set("brand", $("brand").value);
    fd.set("client", $("client").value);
    fd.set("lang", lang);
    fd.set("strict", $("strict").checked ? "true" : "false");
    const zip = $("zip").files[0];
    const target = $("target").value.trim();
    if (zip) fd.set("file", zip);
    else if (target) fd.set("target", target);
    if (!zip && !target) {
      const err = new Error(t("needTarget"));
      err.i18nKey = "needTarget";
      throw err;
    }
    const res = await fetch("/api/scan", { method: "POST", body: fd });
    const data = await res.json();
    if (!res.ok) {
      const err = new Error(friendlyError(data.error || t("fail")));
      if (/target not found/i.test(data.error || "") || /no such file/i.test(data.error || "")) err.i18nKey = "notFound";
      throw err;
    }
    current = data;
    $("results").hidden = false;
    $("verdict-label").textContent = verdictText(data.report.verdict);
    renderCounts(data.report.counts);
    renderFindings();
    refreshCertificate();
    if (!data.report.findings || data.report.findings.length === 0) {
      setStatus("empty", "empty");
    } else {
      setStatus("success", "scanComplete", "", data.report.verdict);
    }
  } catch (err) {
    setStatus("error", "fail", err.i18nKey ? "" : (err.message || ""), "", err.i18nKey || "");
  } finally {
    $("scan-btn").disabled = false;
  }
});

$("filters").addEventListener("click", (ev) => {
  const btn = ev.target.closest("button");
  if (!btn) return;
  filter = btn.dataset.filter;
  document.querySelectorAll("#filters button").forEach((b) => b.classList.toggle("active", b === btn));
  renderFindings();
});

$("print-btn").addEventListener("click", () => {
  const frame = $("cert-frame");
  if (frame && frame.contentWindow) frame.contentWindow.print();
  else window.print();
});

$("approve-form").addEventListener("submit", async (ev) => {
  ev.preventDefault();
  const file = $("approve-file").files[0];
  if (!file) return;
  const fd = new FormData();
  fd.set("file", file);
  fd.set("license", $("approve-license").value);
  fd.set("note", $("approve-note").value);
  const res = await fetch("/api/ledger/approve", { method: "POST", body: fd });
  const data = await res.json();
  if (!res.ok) {
    setStatus("error", "fail", data.error || "");
    return;
  }
  $("approve-form").reset();
  await refreshLedger();
  setStatus("success", "approved");
});

applyI18n();
refreshLedger();
