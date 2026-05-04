package main

import "fmt"

func pageHTML(walletAddr string) string {
	html := fmt.Sprintf(`<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1, maximum-scale=1, user-scalable=no">
<meta name="description" content="B.Relay - AI API中转站。一个API Key调用所有大模型，支持OpenAI、Claude、Gemini等。区块链地址即账户，匿名使用AI。">
<title>B.Relay · AI中转站</title>
<style>
*{margin:0;padding:0;box-sizing:border-box}
body{font-family:Season-Sans,'DM Sans','PingFang SC','Microsoft YaHei',-apple-system,sans-serif;
  background:#05080f;color:#e1e5ed;-webkit-font-smoothing:antialiased;overflow-x:hidden}

/* Nav */
.nav{position:fixed;top:0;left:0;right:0;z-index:100;
  background:rgba(5,8,15,.85);backdrop-filter:blur(20px);-webkit-backdrop-filter:blur(20px);
  border-bottom:1px solid rgba(255,255,255,.06);padding:0 2rem;height:64px;
  display:flex;align-items:center;gap:1.5rem}
.nav-logo{font-size:1.25rem;font-weight:700;background:linear-gradient(135deg,#10a37f,#48d1a0);
  -webkit-background-clip:text;-webkit-text-fill-color:transparent;background-clip:text}
.nav-links{display:flex;gap:1.5rem;margin-left:2rem}
.nav-links a{color:#8892a4;text-decoration:none;font-size:.85rem;transition:color .2s}
.nav-links a:hover{color:#e1e5ed}
.nav-right{margin-left:auto;display:flex;align-items:center;gap:.75rem}
.nav-badge{background:rgba(16,163,127,.12);color:#10a37f;padding:.25rem .75rem;border-radius:9999px;
  font-size:.75rem;font-weight:500}

/* Hero */
.hero{min-height:90vh;display:flex;flex-direction:column;align-items:center;justify-content:center;
  text-align:center;padding:8rem 2rem 4rem;position:relative;overflow:hidden}
.hero-bg{position:absolute;inset:0;background:
  radial-gradient(ellipse 50% 50% at 20% 50%,rgba(16,163,127,.08),transparent),
  radial-gradient(ellipse 50% 50% at 80% 50%,rgba(72,209,160,.06),transparent);
  pointer-events:none}
.hero-sub{font-size:.8rem;color:#8892a4;letter-spacing:.1em;text-transform:uppercase;margin-bottom:1.5rem}
.hero h1{font-size:clamp(2.2rem,6vw,4rem);font-weight:700;line-height:1.15;margin-bottom:1rem;
  background:linear-gradient(135deg,#e1e5ed 30%,#10a37f 70%,#48d1a0);
  -webkit-background-clip:text;-webkit-text-fill-color:transparent;background-clip:text;
  max-width:720px}
.hero p{font-size:1.05rem;color:#8892a4;max-width:520px;line-height:1.7;margin-bottom:2.5rem}
.hero-cta{display:flex;gap:.75rem;flex-wrap:wrap;justify-content:center}
.hero-cta .btn{display:inline-flex;align-items:center;gap:.5rem;padding:.7rem 1.5rem;
  border-radius:9999px;font-size:.9rem;font-weight:500;text-decoration:none;transition:all .2s}
.btn-primary{background:linear-gradient(135deg,#10a37f,#0d8c6c);color:#fff;border:none}
.btn-primary:hover{transform:translateY(-1px);box-shadow:0 4px 20px rgba(16,163,127,.3)}
.btn-secondary{background:rgba(255,255,255,.06);color:#e1e5ed;border:1px solid rgba(255,255,255,.1)}
.btn-secondary:hover{background:rgba(255,255,255,.1)}

/* Stats strip */
.stats-strip{display:flex;justify-content:center;gap:3rem;padding:2rem;flex-wrap:wrap;
  border-top:1px solid rgba(255,255,255,.05);border-bottom:1px solid rgba(255,255,255,.05)}
.stat-item{text-align:center}
.stat-num{font-size:1.8rem;font-weight:700;color:#10a37f}
.stat-label{font-size:.75rem;color:#8892a4;margin-top:.2rem}

/* Section */
.section{max-width:1100px;margin:0 auto;padding:5rem 2rem}
.section-title{text-align:center;margin-bottom:3rem}
.section-title h2{font-size:1.8rem;font-weight:700;margin-bottom:.5rem}
.section-title p{color:#8892a4;font-size:.95rem;max-width:500px;margin:0 auto}

/* Feature cards */
.features{display:grid;grid-template-columns:repeat(auto-fit,minmax(230px,1fr));gap:1rem;margin-bottom:3rem}
.feature{background:linear-gradient(180deg,rgba(255,255,255,.03),transparent);
  border:1px solid rgba(255,255,255,.06);border-radius:16px;padding:1.5rem;transition:all .3s}
.feature:hover{border-color:#10a37f40;transform:translateY(-3px)}
.feature-icon{font-size:1.5rem;margin-bottom:.75rem;width:44px;height:44px;
  background:rgba(16,163,127,.1);border-radius:12px;display:flex;align-items:center;justify-content:center}
.feature h3{font-size:.95rem;font-weight:600;margin-bottom:.4rem}
.feature p{font-size:.82rem;color:#8892a4;line-height:1.5}

/* Code block */
.code-block{background:#0a0e17;border:1px solid rgba(255,255,255,.06);border-radius:16px;
  padding:1.5rem;font-family:'SF Mono','Fira Code',monospace;font-size:.82rem;line-height:1.8;
  color:#8892a4;overflow-x:auto;margin-bottom:3rem}
.code-block .hl{color:#10a37f}
.code-block .cm{color:#586b7a}
.code-block .kw{color:#f778ba}
.code-block .str{color:#fdcb6e}

/* Models table */
.models-grid{display:grid;grid-template-columns:repeat(auto-fill,minmax(120px,1fr));gap:.5rem}
.model-chip{background:rgba(255,255,255,.03);border:1px solid rgba(255,255,255,.06);
  border-radius:9999px;padding:.4rem .8rem;font-size:.78rem;color:#8892a4;text-align:center;
  transition:all .2s}
.model-chip:hover{border-color:#10a37f40;color:#e1e5ed}

/* Wallet bar */
.wallet-bar{background:linear-gradient(135deg,rgba(16,163,127,.08),rgba(16,163,127,.02));
  border:1px solid rgba(16,163,127,.15);border-radius:16px;padding:1.25rem 1.5rem;
  display:flex;align-items:center;justify-content:space-between;flex-wrap:wrap;gap:1rem;
  margin-bottom:3rem}
.wallet-bar .label{font-size:.75rem;color:#8892a4}
.wallet-bar .addr{font-family:'SF Mono',monospace;font-size:.9rem;color:#10a37f;word-break:break-all}
.wallet-bar .credits{font-size:1.2rem;font-weight:700;color:#fdcb6e}
.wallet-bar .btn-sm{background:rgba(255,255,255,.08);border:1px solid rgba(255,255,255,.1);
  color:#8892a4;padding:.3rem .8rem;border-radius:9999px;font-size:.75rem;cursor:pointer;transition:all .2s}
.wallet-bar .btn-sm:hover{background:rgba(255,255,255,.12);color:#e1e5ed}

/* Footer */
.footer{text-align:center;padding:3rem 2rem;color:#586b7a;font-size:.82rem;border-top:1px solid rgba(255,255,255,.04)}
.footer a{color:#10a37f;text-decoration:none}

/* Logs table */
table{width:100%;border-collapse:collapse;font-size:.82rem;margin-top:1rem}
th,td{padding:.5rem .5rem;text-align:left;border-bottom:1px solid rgba(255,255,255,.04)}
th{color:#586b7a;font-size:.7rem;text-transform:uppercase;font-weight:500}
.log-success{color:#3fb950}
.log-error{color:#f85149}

@media(max-width:768px){
  .nav-links{display:none}
  .hero h1{font-size:1.8rem}
  .stats-strip{gap:1.5rem}
  .stat-num{font-size:1.4rem}
  .wallet-bar{padding:1rem}
}
</style>
<link rel="preconnect" href="https://fonts.googleapis.com">
<link href="https://fonts.googleapis.com/css2?family=Inter:wght@400;500;600;700;800&family=DM+Sans:wght@400;500;600;700&display=swap" rel="stylesheet">
</head>
<body>

<!-- Nav -->
<div class="nav">
<div class="nav-logo">B.Relay</div>
<div class="nav-links">
<a href="#models">模型</a>
<a href="#api">API</a>
<a href="#docs">文档</a>
</div>
<div class="nav-right">
<span class="nav-badge" id="modelCount">0 模型</span>
<span class="nav-badge" id="reqCount">0 请求</span>
</div>
</div>

<!-- Hero -->
<div class="hero">
<div class="hero-bg"></div>
<div class="hero-sub">⚡ AI API Relay Station</div>
<h1>一个 API Key<br>调用所有大模型</h1>
<p>兼容 OpenAI API 格式 · 聚合 GPT-4o / Claude / DeepSeek · Web3 钱包即账户 · 即开即用</p>
<div class="hero-cta">
<a href="#" class="btn btn-primary" onclick="newWallet();return false">🎁 领取 500,000 积分</a>
<a href="https://github.com/harodggg/bai-relay" class="btn btn-secondary">GitHub →</a>
</div>
</div>

<!-- Stats -->
<div class="stats-strip">
<div class="stat-item"><div class="stat-num" id="totalModels">0</div><div class="stat-label">可用模型</div></div>
<div class="stat-item"><div class="stat-num" id="totalReqs">0</div><div class="stat-label">已处理请求</div></div>
<div class="stat-item"><div class="stat-num" id="totalTokens">0</div><div class="stat-label">消耗 Token</div></div>
<div class="stat-item"><div class="stat-num" style="color:#fdcb6e" id="quotaVal">500K</div><div class="stat-label">可用积分</div></div>
</div>

<div class="section" id="wallet">
<div class="wallet-bar">
<div>
<div class="label">🔑 我的钱包</div>
<div class="addr" id="walletAddr">%s</div>
</div>
<div style="display:flex;align-items:center;gap:1rem;flex-wrap:wrap">
<span>积分: <span class="credits" id="creditDisplay">500,000</span></span>
<button class="btn-sm" onclick="newWallet()">🔄 新钱包</button>
</div>
</div>
</div>

<div class="section" id="features">
<div class="section-title"><h2>为什么选择 B.Relay</h2></div>
<div class="features">
<div class="feature">
<div class="feature-icon">🔑</div>
<h3>一个 Key 全模型</h3>
<p>同一个 API Key 调用 GPT-4o、Claude、DeepSeek 等所有主流模型</p>
</div>
<div class="feature">
<div class="feature-icon">⛓️</div>
<h3>Web3 原生</h3>
<p>区块链地址即账户，无需邮箱手机号，匿名使用 AI 服务</p>
</div>
<div class="feature">
<div class="feature-icon">🎁</div>
<h3>500,000 积分</h3>
<p>新用户注册即送 50 万免费积分，零门槛开始体验</p>
</div>
<div class="feature">
<div class="feature-icon">🔌</div>
<h3>OpenAI 兼容</h3>
<p>完全兼容 OpenAI API 格式，一行代码切换，零迁移成本</p>
</div>
</div>
</div>

<div class="section" id="models">
<div class="section-title"><h2>可用模型</h2><p>通过一个统一接口调用全球最前沿的 AI 模型</p></div>
<div class="models-grid" id="modelsGrid"></div>
</div>

<div class="section" id="api">
<div class="section-title"><h2>快速接入</h2><p>兼容 OpenAI SDK，一行代码切换</p></div>
<div class="code-block">
<span class="cm"># 使用 curl 调用</span><br>
curl <span class="hl">https://ai.guohongjie.asia/v1/chat/completions</span> \<br>
&nbsp;&nbsp;-H <span class="hl">"Authorization: Bearer <span id="apiKeyDisplay">%s</span>"</span> \<br>
&nbsp;&nbsp;-H <span class="hl">"Content-Type: application/json"</span> \<br>
&nbsp;&nbsp;-d '{<br>
&nbsp;&nbsp;&nbsp;&nbsp;<span class="str">"model"</span>: <span class="str">"gpt-4o-mini"</span>,<br>
&nbsp;&nbsp;&nbsp;&nbsp;<span class="str">"messages"</span>: [{<span class="str">"role"</span>: <span class="str">"user"</span>, <span class="str">"content"</span>: <span class="str">"你好"</span>}]<br>
&nbsp;&nbsp;}'
</div>

<div class="code-block" style="padding:1rem 1.5rem">
<span class="cm"># Python 使用</span><br>
<span class="kw">from</span> openai <span class="kw">import</span> OpenAI<br><br>
client = OpenAI(<br>
&nbsp;&nbsp;api_key=<span class="str">"<span id="apiKeyDisplay2">%s</span>"</span>,<br>
&nbsp;&nbsp;base_url=<span class="str">"https://ai.guohongjie.asia"</span><br>
)<br>
response = client.chat.completions.create(<br>
&nbsp;&nbsp;model=<span class="str">"gpt-4o-mini"</span>,<br>
&nbsp;&nbsp;messages=[{<span class="str">"role"</span>:<span class="str">"user"</span>, <span class="str">"content"</span>:<span class="str">"你好"</span>}]<br>
)
</div>
</div>

<div class="section" id="logs">
<div class="section-title"><h2>最近请求</h2></div>
<table><thead><tr><th>模型</th><th>状态</th><th>Token</th><th>耗时</th><th>时间</th></tr></thead>
<tbody id="logsBody"></tbody></table>
</div>

<div class="footer">
B.Relay · 基于开放 API 标准构建 · <a href="https://github.com/harodggg/bai-relay">GitHub</a> · <a href="https://ai.guohongjie.asia">ai.guohongjie.asia</a>
</div>

<script>
const WALLET='%s';
async function refresh(){
  try{
    const r=await fetch('/admin/stats').then(r=>r.json());
    document.getElementById('totalModels').textContent=r.models;
    document.getElementById('totalReqs').textContent=r.total_requests;
    document.getElementById('totalTokens').textContent=r.total_tokens.toLocaleString();
    document.getElementById('quotaVal').textContent=(500000/1000).toFixed(0)+'K';
    document.getElementById('modelCount').textContent=r.models+' 模型';
    document.getElementById('reqCount').textContent=r.total_requests+' 请求';
    if(r.model_list){
      document.getElementById('modelsGrid').innerHTML=r.model_list.map(m=>
        '<div class="model-chip">'+m.id+'</div>').join('');
    }
    const l=await fetch('/admin/logs').then(r=>r.json());
    if(l.logs){
      document.getElementById('logsBody').innerHTML=l.logs.slice(0,10).map(e=>{
        const t=new Date(e.created_at*1000);
        const ts=t.getHours().toString().padStart(2,'0')+':'+t.getMinutes().toString().padStart(2,'0');
        return '<tr><td>'+e.model+'</td><td class="'+(e.success?'log-success':'log-error')+'">'+(e.success?'✓ 成功':'✗ '+String(e.error).slice(0,15))+'</td><td>'+e.total_tokens+'</td><td>'+e.duration+'ms</td><td style="color:#586b7a;font-size:.75rem">'+ts+'</td></tr>';
      }).join('');
    }
  }catch(e){}
}
async function newWallet(){
  const r=await fetch('/api/wallet/new').then(r=>r.json());
  document.getElementById('walletAddr').textContent=r.address;
  document.getElementById('creditDisplay').textContent=r.credits.toLocaleString();
  ['apiKeyDisplay','apiKeyDisplay2'].forEach(id=>{
    if(document.getElementById(id)) document.getElementById(id).textContent=r.address;
  });
  alert('✅ 新钱包已生成！\\n地址: '+r.address+'\\n积分: '+r.credits.toLocaleString());
}
refresh();
setInterval(refresh,3000);
</script>
</body>
</html>`, walletAddr, walletAddr, walletAddr, walletAddr)
	return html
}
