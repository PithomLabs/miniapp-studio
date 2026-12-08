```html
<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Studio</title>
<style>
:root{
  --bg:#faf8f4; --surface:#ffffff; --surface-2:#f4f0e8; --surface-3:#eeeadf;
  --line:#e8e3d8; --line-strong:#d4cdbf; --line-focus:#8fa89a;
  --ink:#1a1917; --ink-2:#4a4842; --muted:#6b6a66; --dim:#a8a49b;
  --accent:#2f4a3a; --accent-hover:#243c2e; --accent-soft:#e6ece7;
  --green:#3f7a5a; --green-soft:#e8f1ec;
  --amber:#b27a2f; --amber-soft:#f8eeda;
  --red:#b0413e; --red-soft:#f6e4e3;
  --serif:'Iowan Old Style','Charter','Palatino Linotype',Georgia,serif;
  --sans:-apple-system,BlinkMacSystemFont,'Inter','Segoe UI',Roboto,sans-serif;
  --mono:ui-monospace,SFMono-Regular,Menlo,Consolas,monospace;
}
*{box-sizing:border-box;margin:0;padding:0}
html,body{height:100%}
body{
  background:var(--bg);color:var(--ink);font-family:var(--sans);
  font-size:15px;line-height:1.55;-webkit-font-smoothing:antialiased;
  font-feature-settings:'ss01';
}
button{font:inherit;color:inherit;background:none;border:none;cursor:pointer}
input,textarea{font:inherit;color:inherit}
::selection{background:var(--accent-soft)}
::-webkit-scrollbar{width:10px;height:10px}
::-webkit-scrollbar-thumb{background:var(--line-strong);border-radius:6px}
::-webkit-scrollbar-track{background:transparent}

.shell{display:flex;flex-direction:column;min-height:100dvh;max-width:780px;margin:0 auto;padding:0 24px}

/* ---------- header ---------- */
.chrome{display:flex;justify-content:space-between;align-items:center;gap:12px;padding:18px 0 14px;position:sticky;top:0;background:var(--bg);z-index:20;border-bottom:1px solid transparent;transition:border-color .2s}
body.scrolled .chrome{border-bottom-color:var(--line)}
.brand{font-family:var(--serif);font-size:20px;font-weight:500;letter-spacing:-.02em;white-space:nowrap}
.project-switch{display:flex;align-items:center;gap:8px;margin-left:4px;padding:4px 10px;border-radius:8px;border:1px solid transparent;transition:border-color .15s,background .15s}
.project-switch:hover{background:var(--surface-2);border-color:var(--line)}
.project-switch .chev{color:var(--dim);font-size:11px}
.chrome-left{display:flex;align-items:center;gap:2px;min-width:0}
.chrome-right{display:flex;align-items:center;gap:4px}
.iconbtn{display:inline-flex;align-items:center;gap:6px;padding:7px 12px;border-radius:8px;font-size:13px;color:var(--muted);transition:background .15s,color .15s}
.iconbtn:hover{background:var(--surface-2);color:var(--ink)}
.status-dot{width:6px;height:6px;border-radius:50%;background:var(--green);display:inline-block}
.status-dot.amber{background:var(--amber)}

/* dropdown menu */
.menu{position:absolute;top:calc(100% + 6px);right:0;background:var(--surface);border:1px solid var(--line);border-radius:10px;padding:6px;min-width:200px;box-shadow:0 4px 20px rgba(0,0,0,.08);display:none;z-index:30}
.menu.open{display:block}
.menu-item{display:flex;justify-content:space-between;align-items:center;padding:8px 12px;border-radius:6px;font-size:13.5px;color:var(--ink);text-align:left;width:100%}
.menu-item:hover{background:var(--surface-2)}
.menu-item .hint{font-size:11px;color:var(--dim);font-family:var(--mono)}
.menu-sep{height:1px;background:var(--line);margin:4px 6px}
.chrome-right-wrap{position:relative}

/* project dropdown */
.project-dropdown{position:absolute;top:calc(100% + 6px);left:0;background:var(--surface);border:1px solid var(--line);border-radius:10px;padding:6px;min-width:240px;box-shadow:0 4px 20px rgba(0,0,0,.08);display:none;z-index:30}
.project-dropdown.open{display:block}
.pd-item{display:flex;flex-direction:column;padding:8px 12px;border-radius:6px;text-align:left;width:100%}
.pd-item:hover{background:var(--surface-2)}
.pd-item .pd-name{font-size:13.5px;font-weight:500;color:var(--ink)}
.pd-item .pd-meta{font-size:11.5px;color:var(--muted);margin-top:1px}
.pd-item.active{background:var(--accent-soft)}
.chrome-left-wrap{position:relative}

/* ---------- feed ---------- */
.feed{flex:1;padding-bottom:120px}

/* headline */
.headline{padding:36px 0 44px}
.day-date{font-size:12px;color:var(--muted);letter-spacing:.08em;text-transform:uppercase;margin-bottom:18px;font-weight:500}
.headline-row{display:flex;align-items:baseline;gap:20px;flex-wrap:wrap}
.headline-number{font-family:var(--serif);font-size:clamp(40px,6vw,54px);font-weight:400;letter-spacing:-.035em;line-height:.95;color:var(--ink)}
.headline-context{font-size:13.5px;color:var(--muted);line-height:1.5}
.headline-context strong{color:var(--green);font-weight:500}

/* groups */
.group{margin-bottom:40px}
.group-head{display:flex;align-items:baseline;gap:10px;margin-bottom:14px;padding-bottom:10px;border-bottom:1px solid var(--line)}
.group-title{font-size:11.5px;font-weight:600;letter-spacing:.1em;text-transform:uppercase;color:var(--ink-2)}
.group-count{font-size:11.5px;color:var(--muted);font-variant-numeric:tabular-nums;font-weight:500}
.group-hint{font-size:12px;color:var(--muted);margin-left:auto;font-style:italic}
.group-empty{font-size:13.5px;color:var(--dim);padding:14px 2px;font-style:italic}

/* decision card */
.decision{background:var(--surface);border:1px solid var(--line);border-radius:14px;padding:22px;margin-bottom:12px;transition:border-color .15s,box-shadow .15s}
.decision:hover{border-color:var(--line-strong);box-shadow:0 1px 3px rgba(0,0,0,.025)}
.decision.leaving{opacity:0;transform:translateY(-6px);transition:opacity .3s,transform .3s}
.decision-title{font-size:16.5px;font-weight:600;letter-spacing:-.012em;color:var(--ink);margin-bottom:5px;line-height:1.35}
.decision-meta{font-size:13.5px;color:var(--ink-2);margin-bottom:14px}
.decision-meta .sep{color:var(--dim);margin:0 8px}
.decision-context{font-size:14px;color:var(--muted);margin-bottom:18px;padding:12px 16px;background:var(--surface-2);border-radius:9px;line-height:1.55}
.decision-actions{display:flex;gap:8px;align-items:center;flex-wrap:wrap}

/* buttons */
.btn{font-size:14px;font-weight:500;padding:9px 18px;border-radius:9px;border:1px solid transparent;transition:background .1s,border-color .1s,color .1s;display:inline-flex;align-items:center;gap:6px;white-space:nowrap}
.btn-primary{background:var(--accent);color:#fff}
.btn-primary:hover{background:var(--accent-hover)}
.btn-secondary{background:var(--surface);color:var(--ink);border-color:var(--line-strong)}
.btn-secondary:hover{background:var(--surface-2)}
.btn-ghost{background:none;color:var(--muted);padding:9px 10px}
.btn-ghost:hover{color:var(--ink)}
.btn:disabled{opacity:.4;cursor:default}

/* details expansion */
.details{margin-top:18px;padding-top:16px;border-top:1px solid var(--line);display:none}
.decision.expanded .details{display:block}
.detail-row{display:flex;gap:16px;padding:7px 0;font-size:13.5px;line-height:1.5}
.detail-label{color:var(--muted);flex:0 0 110px;font-size:12.5px;font-weight:500}
.detail-value{color:var(--ink-2);flex:1}
.detail-value .check{color:var(--green);margin-right:2px}
body.dev .dev-only{display:inline!important}
.dev-only{display:none}

/* running quietly */
.quiet{background:var(--surface);border:1px solid var(--line);border-radius:12px;overflow:hidden}
.quiet-row{display:flex;justify-content:space-between;align-items:center;padding:15px 20px;border-bottom:1px solid var(--line);font-size:14px;gap:14px}
.quiet-row:last-child{border-bottom:none}
.quiet-what{display:flex;align-items:center;gap:11px;color:var(--ink-2);min-width:0}
.quiet-what .indicator{width:6px;height:6px;border-radius:50%;background:var(--green);opacity:.7;flex-shrink:0;animation:gentlePulse 2.4s ease-in-out infinite}
.quiet-what .indicator.stuck{background:var(--amber);animation:none;opacity:1}
@keyframes gentlePulse{0%,100%{opacity:.55}50%{opacity:.95}}
.quiet-what .label{overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.quiet-status{color:var(--muted);font-size:12.5px;font-variant-numeric:tabular-nums;flex-shrink:0;text-align:right}
.quiet-status .wunit{font-family:var(--mono);color:var(--dim);font-size:11px;margin-right:6px}

/* done today */
.receipt{display:flex;align-items:baseline;gap:16px;padding:12px 2px;font-size:14px;color:var(--ink-2);cursor:pointer;border-radius:6px;transition:background .1s;position:relative}
.receipt:hover{background:var(--surface-2)}
.receipt-time{font-size:12.5px;color:var(--dim);font-variant-numeric:tabular-nums;flex:0 0 66px;font-family:var(--mono)}
.receipt-what{flex:1;line-height:1.5}
.receipt-what strong{font-weight:500;color:var(--ink)}
.receipt-arrow{color:var(--dim);font-size:12px;opacity:0;transition:opacity .1s;align-self:center}
.receipt:hover .receipt-arrow{opacity:1}
.receipt.deferred .receipt-what{color:var(--muted)}
.receipt.deferred .receipt-what strong{color:var(--ink-2)}
.receipt.deferred::after{content:"deferred";font-size:10.5px;color:var(--amber);font-weight:600;letter-spacing:.06em;text-transform:uppercase;align-self:center;background:var(--amber-soft);padding:2px 8px;border-radius:4px;margin-left:4px}

/* receipt expand */
.receipt-detail{display:none;background:var(--surface-2);border-radius:8px;padding:14px 18px;margin:-4px 0 10px 82px;font-size:12.5px;color:var(--ink-2);line-height:1.6}
.receipt-detail.open{display:block}
.receipt-detail .rd-row{display:flex;gap:12px;padding:3px 0}
.receipt-detail .rd-label{color:var(--muted);flex:0 0 80px;font-size:11.5px}
.receipt-detail .rd-value{flex:1;font-family:var(--mono);font-size:11.5px}

/* ---------- composer ---------- */
.composer-wrap{position:fixed;bottom:0;left:0;right:0;padding:14px 24px 20px;background:linear-gradient(to top,var(--bg) 55%,transparent);z-index:15;pointer-events:none}
.composer-inner-wrap{max-width:732px;margin:0 auto;pointer-events:auto}
.suggests{display:flex;gap:6px;flex-wrap:wrap;margin-bottom:10px;justify-content:center}
.suggest{padding:5px 12px;border-radius:999px;border:1px solid var(--line);background:var(--surface);color:var(--muted);font-size:12px;transition:all .15s}
.suggest:hover{border-color:var(--line-strong);color:var(--ink);background:var(--surface-2)}
.composer{display:flex;gap:8px;background:var(--surface);border:1px solid var(--line-strong);border-radius:12px;padding:6px 6px 6px 18px;box-shadow:0 2px 14px rgba(0,0,0,.04);transition:border-color .15s,box-shadow .15s}
.composer:focus-within{border-color:var(--accent);box-shadow:0 2px 18px rgba(47,74,58,.08)}
.composer-input{flex:1;border:none;background:none;font-size:14.5px;color:var(--ink);padding:9px 0;outline:none;min-width:0}
.composer-input::placeholder{color:var(--dim)}
.composer-send{background:var(--accent);color:#fff;border-radius:8px;width:38px;height:38px;font-size:15px;display:grid;place-items:center;transition:background .15s;flex-shrink:0}
.composer-send:hover{background:var(--accent-hover)}
.composer-send:disabled{opacity:.4;cursor:default}

/* ---------- chat thread ---------- */
.chat-thread{position:fixed;bottom:110px;left:0;right:0;display:flex;justify-content:center;z-index:14;pointer-events:none;padding:0 24px}
.chat-inner{max-width:732px;width:100%;display:flex;flex-direction:column;gap:10px;max-height:340px;overflow-y:auto;pointer-events:auto}
.chat-msg{display:flex;gap:10px;animation:slideUp .25s ease-out}
@keyframes slideUp{from{opacity:0;transform:translateY(8px)}to{opacity:1;transform:none}}
.chat-msg.user{justify-content:flex-end}
.chat-bubble{max-width:78%;padding:11px 16px;border-radius:14px;font-size:14px;line-height:1.55}
.chat-msg.user .chat-bubble{background:var(--accent);color:#fff;border-bottom-right-radius:4px}
.chat-msg.studio .chat-bubble{background:var(--surface);border:1px solid var(--line);border-bottom-left-radius:4px;color:var(--ink);box-shadow:0 1px 4px rgba(0,0,0,.03)}
.chat-bubble .drill{display:inline-block;margin-top:6px;font-size:13px;color:var(--accent);text-decoration:underline;text-decoration-color:var(--line-strong);text-underline-offset:3px;cursor:pointer}
.chat-bubble .drill:hover{text-decoration-color:var(--accent)}
.chat-typing{display:flex;gap:4px;padding:14px 18px;background:var(--surface);border:1px solid var(--line);border-radius:14px;border-bottom-left-radius:4px}
.chat-typing span{width:6px;height:6px;border-radius:50%;background:var(--dim);animation:bounce 1.2s ease-in-out infinite}
.chat-typing span:nth-child(2){animation-delay:.15s}
.chat-typing span:nth-child(3){animation-delay:.3s}
@keyframes bounce{0%,60%,100%{transform:none;opacity:.4}30%{transform:translateY(-4px);opacity:1}}

/* ---------- ledger modal ---------- */
.overlay{position:fixed;inset:0;background:rgba(26,25,23,.42);backdrop-filter:blur(2px);z-index:50;display:none;align-items:flex-start;justify-content:center;padding:60px 20px 40px;overflow-y:auto}
.overlay.open{display:flex;animation:fadeIn .18s ease-out}
@keyframes fadeIn{from{opacity:0}to{opacity:1}}
.modal{background:var(--surface);border-radius:16px;max-width:900px;width:100%;max-height:calc(100dvh - 100px);display:flex;flex-direction:column;box-shadow:0 20px 60px rgba(0,0,0,.2);animation:modalIn .2s ease-out}
@keyframes modalIn{from{opacity:0;transform:translateY(12px) scale(.98)}to{opacity:1;transform:none}}
.modal-head{display:flex;justify-content:space-between;align-items:center;padding:18px 24px;border-bottom:1px solid var(--line)}
.modal-title{font-family:var(--serif);font-size:20px;font-weight:500;letter-spacing:-.02em}
.modal-close{width:32px;height:32px;border-radius:8px;display:grid;place-items:center;color:var(--muted);font-size:20px}
.modal-close:hover{background:var(--surface-2);color:var(--ink)}
.modal-body{padding:20px 24px;overflow-y:auto;flex:1}
.ledger-filters{display:flex;gap:6px;margin-bottom:16px;flex-wrap:wrap}
.ledger-filter{padding:5px 12px;border-radius:999px;border:1px solid var(--line);background:none;color:var(--muted);font-size:12.5px;transition:all .15s}
.ledger-filter:hover{border-color:var(--line-strong);color:var(--ink)}
.ledger-filter.on{background:var(--accent-soft);border-color:var(--line-focus);color:var(--accent);font-weight:500}
.ledger-table{width:100%;border-collapse:collapse;font-size:13px}
.ledger-table th{text-align:left;padding:8px 10px;font-size:11px;font-weight:600;letter-spacing:.06em;text-transform:uppercase;color:var(--muted);border-bottom:1px solid var(--line);white-space:nowrap}
.ledger-table td{padding:10px;border-bottom:1px solid var(--surface-3);color:var(--ink-2);vertical-align:top;line-height:1.5}
.ledger-table tr:last-child td{border-bottom:none}
.ledger-table tr:hover td{background:var(--surface-2)}
.ledger-state{padding:2px 8px;border-radius:4px;font-size:11px;font-weight:500;white-space:nowrap}
.ledger-state.pending{background:var(--amber-soft);color:var(--amber)}
.ledger-state.active{background:var(--green-soft);color:var(--green)}
.ledger-state.complete{background:var(--surface-3);color:var(--muted)}
.ledger-ref{font-family:var(--mono);font-size:11px;color:var(--dim)}
.ledger-time{font-family:var(--mono);font-size:11.5px;color:var(--muted);white-space:nowrap}

/* toast */
.toast{position:fixed;bottom:110px;left:50%;transform:translateX(-50%) translateY(20px);background:var(--ink);color:#fff;padding:11px 20px;border-radius:10px;font-size:13.5px;z-index:60;opacity:0;transition:all .3s ease-out;pointer-events:none;box-shadow:0 8px 24px rgba(0,0,0,.2);max-width:calc(100vw - 40px);text-align:center}
.toast.show{opacity:1;transform:translateX(-50%) translateY(0)}

/* responsive */
@media (max-width:640px){
  .shell{padding:0 16px}
  .headline{padding:24px 0 32px}
  .headline-number{font-size:40px}
  .composer-wrap{padding:10px 16px 14px}
  .chat-thread{padding:0 16px}
  .detail-row{flex-direction:column;gap:3px}
  .detail-label{flex:none}
  .receipt-detail{margin-left:0}
  .chrome{padding:14px 0 10px}
  .iconbtn{padding:6px 8px}
  .iconbtn .label{display:none}
  .suggests{justify-content:flex-start}
  .modal-head{padding:14px 18px}
  .modal-body{padding:14px 18px}
}
@media (prefers-reduced-motion:reduce){
  *{animation:none!important;transition:none!important}
}
</style>
</head>
<body>

<div class="shell">
  <header class="chrome">
    <div class="chrome-left">
      <div class="brand">Studio</div>
      <div class="chrome-left-wrap">
        <button class="project-switch" id="projectBtn" aria-haspopup="true">
          <span id="projectName">Invoice Exception Handler</span>
          <span class="chev">▾</span>
        </button>
        <div class="project-dropdown" id="projectDropdown" role="menu">
          <button class="pd-item active" data-project="inv-desk" role="menuitem">
            <span class="pd-name">Invoice Exception Handler</span>
            <span class="pd-meta">Live · 2 pending · 3 running</span>
          </button>
          <button class="pd-item" data-project="vendor-onboard" role="menuitem">
            <span class="pd-name">Vendor Onboarding</span>
            <span class="pd-meta">Live · 1 pending · 4 running</span>
          </button>
          <button class="pd-item" data-project="compliance" role="menuitem">
            <span class="pd-name">Compliance Watch</span>
            <span class="pd-meta">Building · 1 pending</span>
          </button>
        </div>
      </div>
    </div>
    <div class="chrome-right">
      <div class="iconbtn" id="runningStatus" title="System status">
        <span class="status-dot"></span>
        <span class="label">Running</span>
      </div>
      <div class="chrome-right-wrap">
        <button class="iconbtn" id="menuBtn" aria-label="More">
          <span style="font-size:16px;letter-spacing:2px">⋯</span>
        </button>
        <div class="menu" id="menu" role="menu">
          <button class="menu-item" data-menu="ledger" role="menuitem">
            <span>Full ledger</span>
            <span class="hint">⌘L</span>
          </button>
          <button class="menu-item" data-menu="dev" role="menuitem">
            <span>Developer view</span>
            <span class="hint" id="devHint">off</span>
          </button>
          <div class="menu-sep"></div>
          <button class="menu-item" data-menu="pause" role="menuitem">
            <span style="color:var(--red)">Pause all</span>
            <span class="hint">⇧⌘P</span>
          </button>
        </div>
      </div>
    </div>
  </header>

  <main class="feed" id="feed">
    <section class="headline">
      <div class="day-date" id="dayDate"></div>
      <div class="headline-row">
        <div class="headline-number" id="headlineNum">—</div>
        <div class="headline-context" id="headlineCtx"></div>
      </div>
    </section>

    <section class="group" id="needsMeGroup"></section>
    <section class="group" id="runningGroup"></section>
    <section class="group" id="doneGroup"></section>
  </main>
</div>

<div class="chat-thread" id="chatThread" hidden>
  <div class="chat-inner" id="chatInner"></div>
</div>

<div class="composer-wrap">
  <div class="composer-inner-wrap">
    <div class="suggests" id="suggests"></div>
    <form class="composer" id="composerForm">
      <input class="composer-input" id="composerInput" placeholder="Ask or tell Studio anything…" autocomplete="off">
      <button class="composer-send" type="submit" id="composerSend" aria-label="Send">→</button>
    </form>
  </div>
</div>

<div class="overlay" id="ledgerOverlay">
  <div class="modal" role="dialog" aria-labelledby="ledgerTitle">
    <div class="modal-head">
      <div class="modal-title" id="ledgerTitle">Full ledger</div>
      <button class="modal-close" id="ledgerClose" aria-label="Close">×</button>
    </div>
    <div class="modal-body">
      <div class="ledger-filters" id="ledgerFilters"></div>
      <table class="ledger-table">
        <thead>
          <tr>
            <th>Time</th>
            <th>State</th>
            <th>Item</th>
            <th>Ref</th>
          </tr>
        </thead>
        <tbody id="ledgerBody"></tbody>
      </table>
    </div>
  </div>
</div>

<div class="toast" id="toast"></div>

<script>
'use strict';

/* ============================================================
   State — the `items` table as mock data
   ============================================================ */

const SEED_ITEMS = [
  // === Needs me ===
  {
    id: 'itm_inv1042',
    project: 'inv-desk',
    at: '2026-12-09T09:14:00',
    state: 'pending',
    title: 'Review invoice INV-1042',
    detail: 'Acme Corp · $420.50 billed, PO says $402.00',
    evidence: [
      { label: 'Source', value: 'INV-1042.pdf · received 9:14am from ap@acme.example' },
      { label: 'Rule', value: 'Approval required when billed amount differs from PO by more than 1%' },
      { label: 'If approved', value: 'Payment scheduled for Friday. NetSuite updated. Receipt recorded.' },
      { label: 'Already checked', value: 'Vendor identity ✓ · PO exists ✓ · Duplicate scan ✓ · Prior payment history ✓' }
    ],
    actions: [
      { label: 'Approve', kind: 'primary', effect: 'irreversible', digest: 'sha256:9f3c…e2' },
      { label: 'Not yet', kind: 'secondary', effect: 'none' }
    ],
    ref: { kind: 'invoice', id: 'INV-1042' },
    dev: { auditId: 'rec_a17f', digest: 'sha256:9f3c…e2' }
  },
  {
    id: 'itm_specv11',
    project: 'inv-desk',
    at: '2026-12-09T10:30:00',
    state: 'pending',
    title: 'Approve spec v1.1 — raise threshold to $600',
    detail: '12 fixtures · 3 scopes · changes auto-resolve threshold from $500 to $600',
    evidence: [
      { label: 'Requested by', value: 'You · "show me the ones over $600 too" · 10:28am' },
      { label: 'Diff', value: 'policies.auto_resolve_threshold_cents: 50000 → 60000' },
      { label: 'Impact', value: '~3 fewer decisions per week; ~$1,200 more auto-resolved' },
      { label: 'Fixtures', value: '12/12 green · adversarial refused · seam test green' }
    ],
    actions: [
      { label: 'Approve', kind: 'primary', effect: 'irreversible', digest: 'sha256:c7e1…a4' },
      { label: 'Request changes', kind: 'secondary', effect: 'none' }
    ],
    ref: { kind: 'spec', id: 'v1.1' },
    dev: { auditId: 'rec_b93d', digest: 'sha256:c7e1…a4', wunit: 'W3' }
  },

  // === Running quietly ===
  {
    id: 'itm_match',
    project: 'inv-desk',
    at: '2026-12-09T09:00:00',
    state: 'active',
    title: 'Matching invoices to purchase orders',
    detail: '47 today · 0 stuck',
    evidence: [],
    actions: [],
    ref: { kind: 'worker', id: 'matcher' },
    dev: { wunit: 'W3', lastEvent: '3s ago' }
  },
  {
    id: 'itm_fixtures',
    project: 'inv-desk',
    at: '2026-12-09T10:28:00',
    state: 'active',
    title: 'Running fixtures for spec v1.1',
    detail: '12/12 green · adversarial refused · seam test green',
    evidence: [],
    actions: [],
    ref: { kind: 'build_unit', id: 'W3-fixtures' },
    dev: { wunit: 'W3', lastEvent: '42s ago' }
  },
  {
    id: 'itm_watch',
    project: 'inv-desk',
    at: '2026-12-09T08:00:00',
    state: 'active',
    title: 'Watching compliance events',
    detail: '1,240 seen · 14 escalated',
    evidence: [],
    actions: [],
    ref: { kind: 'worker', id: 'compliance-watch' },
    dev: { wunit: 'W6', lastEvent: '8s ago' }
  },
  {
    id: 'itm_sync',
    project: 'inv-desk',
    at: '2026-12-09T11:45:00',
    state: 'active',
    title: 'Syncing vendor records to NetSuite',
    detail: '3 in flight',
    evidence: [],
    actions: [],
    ref: { kind: 'worker', id: 'netsuite-sync' },
    dev: { wunit: 'W7', lastEvent: '1s ago' }
  },

  // === Done today ===
  {
    id: 'itm_paid1039',
    project: 'inv-desk',
    at: '2026-12-09T15:42:00',
    state: 'complete',
    title: 'Paid $2,300 to Initech · INV-1039',
    detail: 'Approved by you at 3:40pm · cleared same day',
    evidence: [
      { label: 'Receipt', value: 'rcpt_9f3c01 · ledger ATTEMPTING→CONFIRMED' },
      { label: 'Amount', value: '$2,300.00 USD' },
      { label: 'Vendor', value: 'Initech LLC' }
    ],
    actions: [],
    ref: { kind: 'audit', id: 'rcpt_9f3c01' },
    dev: { auditId: 'rcpt_9f3c01' }
  },
  {
    id: 'itm_specv10',
    project: 'inv-desk',
    at: '2026-12-09T11:42:00',
    state: 'complete',
    title: 'Spec v1.0 approved and pinned',
    detail: 'sha256:9f3c…e2 · 12 fixtures · 3 scopes · threshold $500',
    evidence: [
      { label: 'Hash', value: 'sha256:9f3c…e2' },
      { label: 'Fixtures', value: '12/12 green' },
      { label: 'Deployed', value: 'inv-desk.studio.example · 11:48am' }
    ],
    actions: [],
    ref: { kind: 'spec', id: 'v1.0' },
    dev: { auditId: 'rec_71b0', wunit: 'W3' }
  },
  {
    id: 'itm_resolved12',
    project: 'inv-desk',
    at: '2026-12-09T11:05:00',
    state: 'complete',
    title: 'Resolved 12 invoice exceptions automatically',
    detail: 'All rate-change mismatches under $500 · no action needed',
    evidence: [
      { label: 'Rule', value: 'auto-resolve rate_change < $500' },
      { label: 'Total delta', value: '$142.30 across 12 invoices' }
    ],
    actions: [],
    ref: { kind: 'batch', id: 'auto-resolve-12' },
    dev: { auditId: 'rec_5c2a' }
  },
  {
    id: 'itm_matched38',
    project: 'inv-desk',
    at: '2026-12-09T09:30:00',
    state: 'complete',
    title: 'Matched 38 invoices to their purchase orders',
    detail: '0 duplicates · 0 vendor mismatches',
    evidence: [
      { label: 'Batch', value: 'matcher · 38 invoices' },
      { label: 'Result', value: '38 matched · 0 exceptions' }
    ],
    actions: [],
    ref: { kind: 'batch', id: 'match-38' },
    dev: { auditId: 'rec_2f81' }
  }
];

const SEED_PROJECTS = {
  'inv-desk': {
    name: 'Invoice Exception Handler',
    headline: '$14,280',
    headlineCtx: 'cleared this week<br><strong>↑ 23%</strong> from last week',
    running: true
  },
  'vendor-onboard': {
    name: 'Vendor Onboarding',
    headline: '12',
    headlineCtx: 'onboardings complete<br><strong>↑ 4</strong> from last week',
    running: true
  },
  'compliance': {
    name: 'Compliance Watch',
    headline: '1,240',
    headlineCtx: 'events watched<br><strong>$0</strong> lost to SLA breach',
    running: true
  }
};

const state = {
  project: 'inv-desk',
  items: JSON.parse(JSON.stringify(SEED_ITEMS)),
  dev: false,
  chatOpen: false,
  chatHistory: [],
  ledgerOpen: false,
  ledgerFilter: 'all',
  menuOpen: false,
  projectOpen: false,
  paused: false
};

/* ============================================================
   Utilities
   ============================================================ */

const $ = (s, r=document) => r.querySelector(s);
const $$ = (s, r=document) => Array.from(r.querySelectorAll(s));
const esc = s => String(s).replace(/[&<>"']/g, c => ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));

const fmtTime = iso => {
  const d = new Date(iso);
  return d.toLocaleTimeString('en-US', { hour: 'numeric', minute: '2-digit', hour12: true }).replace(' ', '').toLowerCase();
};

const fmtRelative = iso => {
  const diff = Date.now() - new Date(iso).getTime();
  const s = Math.floor(diff / 1000);
  if (s < 60) return s + 's ago';
  const m = Math.floor(s / 60);
  if (m < 60) return m + 'm ago';
  const h = Math.floor(m / 60);
  if (h < 24) return h + 'h ago';
  return Math.floor(h / 24) + 'd ago';
};

const toast = (msg) => {
  const el = $('#toast');
  el.textContent = msg;
  el.classList.add('show');
  clearTimeout(el._t);
  el._t = setTimeout(() => el.classList.remove('show'), 2600);
};

/* ============================================================
   Bucket queries — derived from state, not stored separately
   ============================================================ */

const pendingItems = () => state.items
  .filter(i => i.project === state.project && i.state === 'pending')
  .sort((a, b) => new Date(b.at) - new Date(a.at));

const activeItems = () => state.items
  .filter(i => i.project === state.project && i.state === 'active')
  .sort((a, b) => new Date(a.at) - new Date(b.at));

const completeItems = () => {
  const cutoff = Date.now() - 24 * 3600 * 1000;
  return state.items
    .filter(i => i.project === state.project && i.state === 'complete' && new Date(i.at).getTime() > cutoff)
    .sort((a, b) => new Date(b.at) - new Date(a.at));
};

/* ============================================================
   Renderers
   ============================================================ */

function renderHeadline() {
  const p = SEED_PROJECTS[state.project] || SEED_PROJECTS['inv-desk'];
  const d = new Date();
  $('#dayDate').textContent = d.toLocaleDateString('en-US', { weekday: 'long', month: 'long', day: 'numeric' });
  $('#headlineNum').textContent = p.headline;
  $('#headlineCtx').innerHTML = p.headlineCtx;
}

function renderNeedsMe() {
  const items = pendingItems();
  const el = $('#needsMeGroup');
  if (!items.length) {
    el.innerHTML = `
      <div class="group-head">
        <span class="group-title">Needs you</span>
        <span class="group-count">0</span>
        <span class="group-hint">all clear — nothing needs your attention</span>
      </div>`;
    return;
  }
  el.innerHTML = `
    <div class="group-head">
      <span class="group-title">Needs you</span>
      <span class="group-count">${items.length}</span>
      <span class="group-hint">nothing else needs your attention</span>
    </div>
    ${items.map(renderDecision).join('')}`;
}

function renderDecision(item) {
  const actionsHtml = item.actions.map(a =>
    `<button class="btn btn-${a.kind === 'primary' ? 'primary' : 'secondary'}" data-action="${esc(a.label)}" data-item="${item.id}">${esc(a.label)}</button>`
  ).join('');

  const detailsHtml = `
    <div class="details" data-details="${item.id}">
      ${item.evidence.map(e => `
        <div class="detail-row">
          <div class="detail-label">${esc(e.label)}</div>
          <div class="detail-value">${esc(e.value)}</div>
        </div>`).join('')}
      ${item.dev ? `
        <div class="detail-row dev-only" style="display:none">
          <div class="detail-label">Audit</div>
          <div class="detail-value mono" style="font-family:var(--mono);font-size:12px;color:var(--dim)">${esc(item.dev.auditId || '—')} ${item.dev.wunit ? '· ' + esc(item.dev.wunit) : ''}</div>
        </div>` : ''}
    </div>`;

  return `
    <article class="decision" data-item-card="${item.id}">
      <div class="decision-title">${esc(item.title)}</div>
      <div class="decision-meta">${esc(item.detail)}</div>
      <div class="decision-actions">
        ${actionsHtml}
        <button class="btn btn-ghost" data-toggle="${item.id}">See details</button>
      </div>
      ${detailsHtml}
    </article>`;
}

function renderRunning() {
  const items = activeItems();
  const el = $('#runningGroup');
  if (!items.length) {
    el.innerHTML = `
      <div class="group-head">
        <span class="group-title">Running quietly</span>
        <span class="group-hint">no action needed</span>
      </div>
      <div class="group-empty">Nothing running right now.</div>`;
    return;
  }
  el.innerHTML = `
    <div class="group-head">
      <span class="group-title">Running quietly</span>
      <span class="group-hint">no action needed</span>
    </div>
    <div class="quiet">
      ${items.map(i => `
        <div class="quiet-row">
          <div class="quiet-what">
            <span class="indicator ${i.detail.includes('stuck') ? 'stuck' : ''}"></span>
            <span class="label">${esc(i.title)}</span>
          </div>
          <div class="quiet-status">
            ${i.dev && i.dev.wunit ? `<span class="wunit dev-only">${esc(i.dev.wunit)}</span>` : ''}
            ${esc(i.detail)}
          </div>
        </div>`).join('')}
    </div>`;
}

function renderDone() {
  const items = completeItems();
  const el = $('#doneGroup');
  if (!items.length) {
    el.innerHTML = `
      <div class="group-head">
        <span class="group-title">Done today</span>
        <span class="group-count">0</span>
      </div>
      <div class="group-empty">Nothing completed today yet.</div>`;
    return;
  }
  el.innerHTML = `
    <div class="group-head">
      <span class="group-title">Done today</span>
      <span class="group-count">${items.length}</span>
      <span class="group-hint">every action receipted</span>
    </div>
    ${items.map(renderReceipt).join('')}`;
}

function renderReceipt(item) {
  const deferred = item.decision === 'deferred';
  const evidenceHtml = item.evidence.map(e =>
    `<div class="rd-row"><span class="rd-label">${esc(e.label)}</span><span class="rd-value">${esc(e.value)}</span></div>`
  ).join('');
  return `
    <div class="receipt ${deferred ? 'deferred' : ''}" data-receipt="${item.id}">
      <div class="receipt-time">${fmtTime(item.at)}</div>
      <div class="receipt-what"><strong>${esc(item.title.split('·')[0].trim())}</strong>${item.title.includes('·') ? ' · ' + esc(item.title.split('·').slice(1).join('·').trim()) : ''}</div>
      <div class="receipt-arrow">→</div>
    </div>
    <div class="receipt-detail" data-receipt-detail="${item.id}">
      ${evidenceHtml || '<div class="rd-row"><span class="rd-value" style="color:var(--dim)">No additional evidence recorded.</span></div>'}
      ${item.dev && item.dev.auditId ? `<div class="rd-row dev-only" style="display:none"><span class="rd-label">Audit</span><span class="rd-value">${esc(item.dev.auditId)}</span></div>` : ''}
    </div>`;
}

function renderAll() {
  renderHeadline();
  renderNeedsMe();
  renderRunning();
  renderDone();
  renderSuggests();
  $('#projectName').textContent = (SEED_PROJECTS[state.project] || {}).name || state.project;
  document.body.classList.toggle('dev', state.dev);
  $('#devHint').textContent = state.dev ? 'on' : 'off';
  if (state.dev) $$('.dev-only').forEach(el => el.style.display = 'inline');
  else $$('.dev-only').forEach(el => el.style.display = 'none');
}

/* ============================================================
   Suggests (chat prompts)
   ============================================================ */

function renderSuggests() {
  const pending = pendingItems().length;
  const suggests = [];
  if (pending > 0) suggests.push("What's blocking?");
  suggests.push('Show me the spec');
  if (pending > 0) suggests.push('Defer both for now');
  suggests.push('Change threshold to $600');
  $('#suggests').innerHTML = suggests.map(s =>
    `<button class="suggest" data-suggest="${esc(s)}">${esc(s)}</button>`
  ).join('');
}

/* ============================================================
   Decision actions
   ============================================================ */

function decide(itemId, actionLabel) {
  const item = state.items.find(i => i.id === itemId);
  if (!item || item.state !== 'pending') return;

  const isDefer = /not yet|defer|request changes|reject/i.test(actionLabel);
  const decision = isDefer ? 'deferred' : 'approved';

  // Animate out
  const card = $(`[data-item-card="${itemId}"]`);
  if (card) card.classList.add('leaving');

  setTimeout(() => {
    item.state = 'complete';
    item.decision = decision;
    item.decidedAt = new Date().toISOString();
    item.decidedBy = 'you';
    item.at = item.decidedAt;

    if (decision === 'approved') {
      const receipt = {
        id: 'itm_' + Math.random().toString(16).slice(2, 8),
        project: item.project,
        at: new Date().toISOString(),
        state: 'complete',
        title: receiptTitleFor(item),
        detail: 'Approved by you · receipt recorded',
        evidence: [
          { label: 'Receipt', value: 'rcpt_' + Math.random().toString(16).slice(2, 8) },
          { label: 'Decision', value: 'approved by you at ' + new Date().toLocaleTimeString('en-US', { hour: 'numeric', minute: '2-digit' }) }
        ],
        actions: [],
        ref: { kind: 'audit', id: 'rcpt_' + Math.random().toString(16).slice(2, 8) }
      };
      state.items.push(receipt);
      toast('✓ ' + item.title + ' — receipt recorded');
    } else {
      toast('Deferred — moved to Done today');
    }

    renderAll();
  }, 280);
}

function receiptTitleFor(item) {
  if (item.ref.kind === 'invoice') {
    return 'Approved ' + item.ref.id + ' · payment scheduled';
  }
  if (item.ref.kind === 'spec') {
    return 'Spec ' + item.ref.id + ' approved and pinned';
  }
  return 'Approved: ' + item.title;
}

/* ============================================================
   Chat
   ============================================================ */

const CHAT_INTENTS = [
  {
    match: /what.*block|status|blocking|what.*need/i,
    reply: () => {
      const items = pendingItems();
      if (!items.length) return { text: 'Nothing is blocking. All clear.' };
      const lines = items.map(i => `• ${i.title}`).join('\n');
      return {
        text: `${items.length} ${items.length === 1 ? 'item needs' : 'items need'} you:\n${lines}`,
        drill: 'Show in Needs me'
      };
    }
  },
  {
    match: /show.*spec|what.*spec|current spec/i,
    reply: () => {
      const spec = state.items.filter(i => i.project === state.project && i.ref.kind === 'spec').sort((a, b) => new Date(b.at) - new Date(a.at))[0];
      if (!spec) return { text: 'No spec has been generated for this project yet.' };
      return {
        text: `Current spec: ${spec.title}\n${spec.detail}`,
        drill: 'Open full ledger'
      };
    }
  },
  {
    match: /defer|skip|not now|snooze/i,
    reply: () => {
      const items = pendingItems();
      if (!items.length) return { text: 'Nothing pending to defer.' };
      items.forEach(i => {
        i.state = 'complete';
        i.decision = 'deferred';
        i.decidedAt = new Date().toISOString();
        i.decidedBy = 'you';
        i.at = i.decidedAt;
      });
      renderAll();
      return { text: `Deferred ${items.length} ${items.length === 1 ? 'item' : 'items'} to Done today. Dependents will stay blocked until you return to them.` };
    }
  },
  {
    match: /change.*threshold|threshold.*\$?\d|raise.*threshold|lower.*threshold/i,
    reply: () => {
      const m = 'Change requested. This requires a new spec version.';
      return {
        text: m + ' A pending spec-approval item will appear in Needs me once the classifier regenerates the spec.',
        drill: 'Show in Needs me'
      };
    }
  },
  {
    match: /pause|stop everything|halt/i,
    reply: () => {
      state.paused = true;
      const pending = pendingItems();
      pending.forEach(i => {
        i.state = 'complete';
        i.decision = 'voided';
        i.decidedAt = new Date().toISOString();
        i.at = i.decidedAt;
      });
      renderAll();
      $('#runningStatus .label').textContent = 'Paused';
      $('#runningStatus .status-dot').classList.add('amber');
      return { text: `Paused. ${pending.length} pending ${pending.length === 1 ? 'item was' : 'items were'} voided. Say "resume" to restart.` };
    }
  },
  {
    match: /resume|unpause|continue/i,
    reply: () => {
      state.paused = false;
      $('#runningStatus .label').textContent = 'Running';
      $('#runningStatus .status-dot').classList.remove('amber');
      return { text: 'Resumed. All workers running again.' };
    }
  },
  {
    match: /build|start.*new|new.*app/i,
    reply: () => ({
      text: 'Starting a new build. A few clarifying questions coming up — 2–3 at most. First: what process is breaking today?'
    })
  }
];

function handleChat(input) {
  const text = input.trim();
  if (!text) return;

  state.chatOpen = true;
  pushChat('user', text);

  // Typing indicator
  const typing = document.createElement('div');
  typing.className = 'chat-msg studio';
  typing.innerHTML = '<div class="chat-typing"><span></span><span></span><span></span></div>';
  $('#chatInner').appendChild(typing);
  scrollChat();

  setTimeout(() => {
    typing.remove();
    const intent = CHAT_INTENTS.find(i => i.match.test(text));
    if (intent) {
      const { text: reply, drill } = intent.reply();
      pushChat('studio', reply, drill);
    } else {
      pushChat('studio', 'I can help with: status, showing the spec, deferring items, changing a threshold, pausing, resuming, or starting a new build. Which would you like?');
    }
  }, 600);
}

function pushChat(role, text, drill) {
  state.chatHistory.push({ role, text, drill });
  const el = document.createElement('div');
  el.className = 'chat-msg ' + role;
  const bubble = document.createElement('div');
  bubble.className = 'chat-bubble';
  bubble.innerHTML = esc(text).replace(/\n/g, '<br>') +
    (drill ? `<br><span class="drill" data-drill="${esc(drill)}">${esc(drill)} →</span>` : '');
  el.appendChild(bubble);
  $('#chatInner').appendChild(el);
  $('#chatThread').hidden = false;
  scrollChat();
}

function scrollChat() {
  const inner = $('#chatInner');
  inner.scrollTop = inner.scrollHeight;
}

/* ============================================================
   Ledger
   ============================================================ */

function renderLedger() {
  const filters = [
    { key: 'all', label: 'All' },
    { key: 'pending', label: 'Needs me' },
    { key: 'active', label: 'Running' },
    { key: 'complete', label: 'Done today' }
  ];
  $('#ledgerFilters').innerHTML = filters.map(f =>
    `<button class="ledger-filter ${state.ledgerFilter === f.key ? 'on' : ''}" data-lf="${f.key}">${f.label}</button>`
  ).join('');

  const rows = state.items
    .filter(i => i.project === state.project)
    .filter(i => state.ledgerFilter === 'all' || i.state === state.ledgerFilter)
    .sort((a, b) => new Date(b.at) - new Date(a.at));

  if (!rows.length) {
    $('#ledgerBody').innerHTML = `<tr><td colspan="4" style="text-align:center;color:var(--dim);padding:32px">No items match this filter.</td></tr>`;
    return;
  }

  $('#ledgerBody').innerHTML = rows.map(i => `
    <tr>
      <td class="ledger-time">${fmtTime(i.at)}</td>
      <td><span class="ledger-state ${i.state}">${i.state}</span></td>
      <td>
        <div style="font-weight:500;color:var(--ink)">${esc(i.title)}</div>
        <div style="color:var(--muted);font-size:12px;margin-top:2px">${esc(i.detail)}</div>
        ${i.decision ? `<div style="color:var(--dim);font-size:11px;margin-top:2px;text-transform:uppercase;letter-spacing:.05em">${esc(i.decision)}</div>` : ''}
      </td>
      <td class="ledger-ref">${esc(i.ref.kind)}:${esc(i.ref.id)}</td>
    </tr>`).join('');
}

/* ============================================================
   Event wiring
   ============================================================ */

// Decision actions
document.addEventListener('click', e => {
  const actionBtn = e.target.closest('[data-action]');
  if (actionBtn) {
    decide(actionBtn.dataset.item, actionBtn.dataset.action);
    return;
  }

  const toggleBtn = e.target.closest('[data-toggle]');
  if (toggleBtn) {
    const card = toggleBtn.closest('.decision');
    card.classList.toggle('expanded');
    toggleBtn.textContent = card.classList.contains('expanded') ? 'Hide details' : 'See details';
    return;
  }

  const receipt = e.target.closest('[data-receipt]');
  if (receipt) {
    const detail = $(`[data-receipt-detail="${receipt.dataset.receipt}"]`);
    if (detail) detail.classList.toggle('open');
    return;
  }

  const suggest = e.target.closest('[data-suggest]');
  if (suggest) {
    handleChat(suggest.dataset.suggest);
    return;
  }

  const drill = e.target.closest('[data-drill]');
  if (drill) {
    openLedger();
    return;
  }

  const menuItem = e.target.closest('[data-menu]');
  if (menuItem) {
    const action = menuItem.dataset.menu;
    closeMenu();
    if (action === 'ledger') openLedger();
    if (action === 'dev') { state.dev = !state.dev; renderAll(); toast('Developer view ' + (state.dev ? 'on' : 'off')); }
    if (action === 'pause') handleChat('pause everything');
    return;
  }

  const pdItem = e.target.closest('[data-project]');
  if (pdItem) {
    state.project = pdItem.dataset.project;
    closeProject();
    renderAll();
    toast('Switched to ' + SEED_PROJECTS[state.project].name);
    return;
  }

  const ledgerFilter = e.target.closest('[data-lf]');
  if (ledgerFilter) {
    state.ledgerFilter = ledgerFilter.dataset.lf;
    renderLedger();
    return;
  }

  // Close menus on outside click
  if (!e.target.closest('#menuBtn') && !e.target.closest('#menu')) closeMenu();
  if (!e.target.closest('#projectBtn') && !e.target.closest('#projectDropdown')) closeProject();
});

// Menu
$('#menuBtn').addEventListener('click', e => {
  e.stopPropagation();
  state.menuOpen = !state.menuOpen;
  $('#menu').classList.toggle('open', state.menuOpen);
  closeProject();
});

function closeMenu() {
  state.menuOpen = false;
  $('#menu').classList.remove('open');
}

// Project
$('#projectBtn').addEventListener('click', e => {
  e.stopPropagation();
  state.projectOpen = !state.projectOpen;
  $('#projectDropdown').classList.toggle('open', state.projectOpen);
  closeMenu();
});

function closeProject() {
  state.projectOpen = false;
  $('#projectDropdown').classList.remove('open');
}

// Composer
$('#composerForm').addEventListener('submit', e => {
  e.preventDefault();
  const input = $('#composerInput');
  const text = input.value.trim();
  if (!text) return;
  input.value = '';
  handleChat(text);
});

// Escape
document.addEventListener('keydown', e => {
  if (e.key === 'Escape') {
    closeMenu();
    closeProject();
    closeLedger();
    $('#chatThread').hidden = true;
    state.chatHistory = [];
  }
  if ((e.metaKey || e.ctrlKey) && e.key === 'l') {
    e.preventDefault();
    openLedger();
  }
});

// Ledger
function openLedger() {
  state.ledgerOpen = true;
  $('#ledgerOverlay').classList.add('open');
  renderLedger();
}

function closeLedger() {
  state.ledgerOpen = false;
  $('#ledgerOverlay').classList.remove('open');
}

$('#ledgerClose').addEventListener('click', closeLedger);
$('#ledgerOverlay').addEventListener('click', e => {
  if (e.target === $('#ledgerOverlay')) closeLedger();
});

// Scroll detection for header border
window.addEventListener('scroll', () => {
  document.body.classList.toggle('scrolled', window.scrollY > 8);
}, { passive: true });

/* ============================================================
   Boot
   ============================================================ */

renderAll();
</script>
</body>
</html>
```

This is the complete, single-file UI. Open it directly in a browser — no server, no build step, no dependencies.

## What it demonstrates

**The three buckets, domain-agnostic:**
- **Needs you** — two pending items: one runtime decision (invoice INV-1042), one build decision (spec v1.1 approval). The same card anatomy serves both.
- **Running quietly** — four active items: matcher, fixtures, compliance watcher, NetSuite sync. Each shows a green pulse indicator and a status count. No action needed, ever.
- **Done today** — four completed items with monospace timestamps; click any row to expand its evidence (receipt ID, amount, hash).

**The unified `Item` model in the data:**
Every item in `SEED_ITEMS` has the same nine-field shape — `id, project, at, state, title, detail, evidence[], actions[], ref{kind,id}` plus decision fields. No `DecisionPayload`/`StatusPayload`/`ReceiptPayload` split. The invoice item and the spec-approval item differ only in content, not structure.

**The chat box (six intents, rule-based):**
- `What's blocking?` → summarizes pending items
- `Show me the spec` → pulls current spec
- `Defer both for now` → moves pending to complete with `decision: 'deferred'`
- `Change threshold to $600` → acknowledges, explains new spec needed
- `Pause everything` → voids pending, marks system paused
- `Build me X` → starts clarifying flow

Click any of the suggest chips above the composer to trigger these without typing.

**The `⋯` menu:**
- **Full ledger** (⌘L) — modal with all items, filterable by state, showing time/state/title/ref
- **Developer view** — reveals W-unit IDs on running rows, audit IDs on receipts, hashes in evidence expansions
- **Pause all** — voids pending, marks system paused

**The project switcher:**
Three mock projects (Invoice Exception Handler, Vendor Onboarding, Compliance Watch). Switching changes the headline number, context, and which items appear — proving the shell is project-agnostic.

**The dogfooding proof:**
Item `itm_specv11` (spec approval) and item `itm_inv1042` (invoice review) coexist in the same "Needs you" bucket. Build decisions and runtime decisions are indistinguishable in shape. Approving either moves it to Done today with a receipt — showing the pattern handles both software engineering and business operations without variation.