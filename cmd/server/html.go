package main

import (
	"fmt"
)

func pageHTML(walletAddr string) string {
	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8"><meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>B.Relay · AI 中转站</title>
<style>
*{margin:0;padding:0;box-sizing:border-box}
body{font-family:-apple-system,BlinkMacSystemFont,'Segoe UI','PingFang SC','Microsoft YaHei',sans-serif;background:#050a15;color:#e6edf3;min-height:100vh}
.nav{background:linear-gradient(135deg,#0a1628,#1a0a28);padding:1rem 2rem;display:flex;align-items:center;gap:1rem;flex-wrap:wrap;border-bottom:1px solid #1a2a3a}
.nav h1{font-size:1.4rem;font-weight:700}.nav h1 .b{color:#10a37f}.nav h1 .dot{color:#8b949e}
.badge{background:#1a2a3a;padding:0.2rem 0.7rem;border-radius:999px;font-size:0.72rem;color:#8b949e}
.nav-right{margin-left:auto;display:flex;gap:0.75rem}
.container{max-width:960px;margin:0 auto;padding:2rem}
.hero{text-align:center;padding:4rem 1rem 2.5rem}
.hero h2{font-size:2.5rem;font-weight:800;margin-bottom:0.75rem;background:linear-gradient(135deg,#10a37f,#58a6ff,#f778ba);-webkit-background-clip:text;-webkit-text-fill-color:transparent}
.hero p{color:#8b949e;max-width:600px;margin:0 auto;font-size:1.05rem;line-height:1.7}
.features{display:grid;grid-template-columns:repeat(auto-fit,minmax(200px,1fr));gap:1rem;margin-bottom:2.5rem}
.feature{background:linear-gradient(135deg,#0a1628,#1a0a28);border:1px solid #1a2a3a;border-radius:12px;padding:1.5rem;text-align:center;transition:all 0.3s}
.feature:hover{border-color:#10a37f60;transform:translateY(-2px)}
.feature .icon{font-size:2rem;margin-bottom:0.5rem}
.feature .title{font-size:0.9rem;font-weight:600;margin-bottom:0.3rem}
.feature .desc{font-size:0.78rem;color:#586b7a}
.wallet-box{background:linear-gradient(135deg,#0a1628,#1a0a28);border:1px solid #10a37f30;border-radius:12px;padding:1.5rem;margin-bottom:2rem}
.wallet-box .label{font-size:0.75rem;color:#586b7a;margin-bottom:0.5rem}
.wallet-box .address{background:#050a15;padding:0.75rem 1rem;border-radius:8px;border:1px solid #1a2a3a;font-family:'SF Mono',monospace;font-size:1rem;color:#10a37f;word-break:break-all;margin-bottom:0.75rem}
.wallet-box .row{display:flex;justify-content:space-between;align-items:center;flex-wrap:wrap;gap:0.5rem}
.wallet-box .credits{font-size:1.5rem;font-weight:700;color:#fdcb6e}
.code-block{background:#050a15;border:1px solid #1a2a3a;border-radius:8px;padding:1rem;font-family:'SF Mono',monospace;font-size:0.82rem;line-height:1.8;color:#8b949e;margin-bottom:2rem;overflow-x:auto}
.code-block .hl{color:#10a37f}.code-block .cm{color:#586b7a}.code-block .kw{color:#f778ba}
table{width:100%;border-collapse:collapse;font-size:0.85rem;margin-bottom:2rem}
th,td{padding:0.6rem 0.75rem;text-align:left;border-bottom:1px solid #1a2a3a}
th{color:#586b7a;font-size:0.72rem;text-transform:uppercase;background:#050a15}
.status{color:#3fb950}
.section-title{font-size:0.85rem;color:#8b949e;margin-bottom:0.75rem;display:flex;align-items:center;gap:0.5rem}
.btn{display:inline-block;background:#10a37f;color:#fff;border:none;padding:0.5rem 1.2rem;border-radius:8px;font-size:0.85rem;cursor:pointer;text-decoration:none}
.btn:hover{background:#0d8c6c}
.btn-outline{background:transparent;border:1px solid #1a2a3a;color:#8b949e}
.footer{text-align:center;padding:2rem;color:#586b7a;font-size:0.8rem}
.copy-btn{font-size:0.72rem;color:#10a37f;cursor:pointer;background:none;border:none}
.copy-btn:hover{color:#58a6ff}
@media(max-width:600px){.container{padding:1rem}.hero h2{font-size:1.6rem}.features{grid-template-columns:1fr 1fr}}
</style></head>
<body>
<div class="nav">
<h1><span class="b">B</span><span class="dot">.</span>Relay</h1>
<span class="badge">🔥 新用户 500,000 积分</span>
<span class="badge" id="modelCount">-- 模型</span>
<div class="nav-right"><span class="badge" style="background:#3fb95020;color:#3fb950">● 运行中</span></div>
</div>

<div class="container">
<div class="hero">
<h2>一个 API Key 调用所有大模型</h2>
<p>兼容 OpenAI 格式 · 聚合 GPT-4o / Claude / Gemini / DeepSeek · 区块链地址即账户 · 即开即用</p>
</div>

<div class="features">
<div class="feature"><div class="icon">🔑</div><div class="title">一个 Key 全模型</div><div class="desc">用同一个 API Key 调用所有主流大模型</div></div>
<div class="feature"><div class="icon">⛓️</div><div class="title">Web3 原生</div><div class="desc">区块链地址登录，无需邮箱手机号</div></div>
<div class="feature"><div class="icon">🎁</div><div class="title">50 万免费积分</div><div class="desc">新用户注册即送 500,000 积分</div></div>
<div class="feature"><div class="icon">🚀</div><div class="title">官方直连</div><div class="desc">官方 API 直连，零篡改，低延迟</div></div>
</div>

<div class="wallet-box">
<div class="label">🔑 我的钱包</div>
<div class="address" id="walletAddr">%s</div>
<div class="row">
<span>可用积分: <span class="credits" id="creditDisplay">500,000</span></span>
<button class="btn" onclick="newWallet()">🔄 生成新钱包</button>
</div>
</div>

<div class="section-title">📋 可用模型</div>
<table><thead><tr><th>模型</th><th>提供商</th><th>状态</th></tr></thead>
<tbody id="modelsBody"></tbody></table>

<div class="section-title">🔌 快速接入</div>
<div class="code-block">
<span class="cm"># 使用你的 API Key 调用</span><br>
curl <span class="hl">https://49.13.83.161:9080/v1/chat/completions</span> \<br>
&nbsp;&nbsp;-H <span class="hl">"Authorization: Bearer <span id="apiKeyDisplay">%s</span>"</span> \<br>
&nbsp;&nbsp;-H <span class="hl">"Content-Type: application/json"</span> \<br>
&nbsp;&nbsp;-d '{<br>
&nbsp;&nbsp;&nbsp;&nbsp;"model": "gpt-4o-mini",<br>
&nbsp;&nbsp;&nbsp;&nbsp;"messages": [{"role": "user", "content": "你好"}]<br>
&nbsp;&nbsp;}'
</div>
</div>

<div class="footer">
B.Relay · 基于 B.AI 理念 · <a style="color:#58a6ff" href="https://github.com/harodggg/bai-relay">GitHub</a>
</div>

<script>
const WALLET = '%s';

async function refresh(){
  try{
    const r=await fetch('/admin/stats').then(r=>r.json());
    document.getElementById('modelCount').textContent=r.models+' 模型';
    if(r.model_list){
      document.getElementById('modelsBody').innerHTML=r.model_list.map(m=>
        '<tr><td>'+m.id+'</td><td>'+m.owned_by+'</td><td class="status">● 可用</td></tr>').join('');
    }
  }catch(e){}
}
async function newWallet(){
  const r=await fetch('/api/wallet/new').then(r=>r.json());
  document.getElementById('walletAddr').textContent=r.address;
  document.getElementById('creditDisplay').textContent=r.credits.toLocaleString();
  document.getElementById('apiKeyDisplay').textContent=r.address;
  alert('✅ 新钱包已生成\n地址: '+r.address+'\n积分: '+r.credits);
}
refresh();setInterval(refresh,3000);
</script>
</body>
</html>`, walletAddr, walletAddr, walletAddr)
}
