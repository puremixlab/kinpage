package sitegen

import (
	"fmt"
	"html"
	"math"
	"strings"
	"unicode"
)

// estimateReadMinutes returns the estimated reading time in minutes (min 1)
// for mixed CJK and Latin Markdown content, matching the desktop reader.
func estimateReadMinutes(md string) int {
	cjk := 0
	latinWords := 0
	inWord := false
	for _, r := range md {
		if unicode.Is(unicode.Han, r) || unicode.Is(unicode.Hiragana, r) || unicode.Is(unicode.Katakana, r) || unicode.Is(unicode.Hangul, r) {
			cjk++
			inWord = false
			continue
		}
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			if !inWord {
				latinWords++
				inWord = true
			}
		} else {
			inWord = false
		}
	}
	mins := float64(cjk)/350.0 + float64(latinWords)/220.0
	if mins < 1 {
		return 1
	}
	return int(math.Ceil(mins))
}

func isCJKContent(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Han, r) {
			return true
		}
	}
	return false
}

// withArticleOutline injects the floating desktop-matching outline widget
// (three top-right monochrome buttons + floating TOC tree + live scrollspy +
// hatched reading progress bar + estimated read time) into an article HTML page.
func withArticleOutline(page, title, markdownContent string) string {
	if page == "" || strings.Contains(page, `id="kp-outline-card"`) {
		return page
	}
	mins := estimateReadMinutes(markdownContent)
	cjk := isCJKContent(title + "\n" + markdownContent)

	treeLabel := "TREE"
	emptyLabel := "No section headings"
	minReadLabel := fmt.Sprintf("%d MIN READ", mins)
	moreLabel := "More"
	outlineLabel := "Outline"
	tabsLabel := "Show Tabs"
	if cjk {
		treeLabel = "目录"
		emptyLabel = "本文暂无章节标题"
		minReadLabel = fmt.Sprintf("%d 分钟阅读", mins)
		moreLabel = "更多"
		outlineLabel = "摘要"
		tabsLabel = "显示标签页"
	}

	safeTitle := html.EscapeString(strings.TrimSpace(title))
	if safeTitle == "" {
		safeTitle = "Untitled"
	}

	snippet := `<style id="kp-outline-style">
:root{--kp-ol-bg:rgba(255,255,255,.96);--kp-ol-btn-bg:rgba(255,255,255,.92);--kp-ol-ink:#1d1d1f;--kp-ol-sec:#515154;--kp-ol-muted:#6b7280;--kp-ol-border:rgba(15,23,42,.08);--kp-ol-shadow:rgba(15,23,42,.08);--kp-ol-hover:rgba(15,23,42,.06);--kp-ol-active:rgba(15,23,42,.11);--kp-ol-track:rgba(15,23,42,.08);--kp-ol-hatch:rgba(107,114,128,.28)}
@media(prefers-color-scheme:dark){:root{--kp-ol-bg:rgba(35,37,42,.96);--kp-ol-btn-bg:rgba(28,28,30,.92);--kp-ol-ink:#f5f5f7;--kp-ol-sec:#c7c7cc;--kp-ol-muted:#9ca3af;--kp-ol-border:rgba(255,255,255,.09);--kp-ol-shadow:rgba(0,0,0,.36);--kp-ol-hover:rgba(255,255,255,.09);--kp-ol-active:rgba(255,255,255,.15);--kp-ol-track:rgba(255,255,255,.10);--kp-ol-hatch:rgba(156,163,175,.30)}}
.kp-outline-actions{position:fixed;top:24px;right:20px;z-index:999;display:flex;align-items:center;gap:6px;padding:3px 5px;border-radius:8px;background:var(--kp-ol-btn-bg);backdrop-filter:blur(8px);-webkit-backdrop-filter:blur(8px);font-family:"Segoe UI",system-ui,-apple-system,sans-serif}
.kp-outline-btn{width:28px;height:28px;padding:0;border:0;border-radius:6px;background:transparent;color:var(--kp-ol-sec);display:inline-flex;align-items:center;justify-content:center;cursor:pointer;transition:background-color 120ms cubic-bezier(.2,0,0,1),color 120ms cubic-bezier(.2,0,0,1)}
.kp-outline-btn:hover,.kp-outline-btn:focus-visible{background:var(--kp-ol-hover);color:var(--kp-ol-ink);outline:none}
.kp-outline-btn:focus-visible{box-shadow:0 0 0 2px rgba(0,122,255,.45)}
.kp-outline-btn:active{background:var(--kp-ol-active)}
.kp-outline-btn[aria-expanded="true"]{background:var(--kp-ol-hover);color:var(--kp-ol-ink)}
.kp-outline-btn svg{width:15px;height:15px;stroke:currentColor;fill:none;stroke-width:1.9;stroke-linecap:round;stroke-linejoin:round}
.kp-outline-card{position:fixed;top:66px;right:20px;z-index:998;width:244px;box-sizing:border-box;padding:16px;border-radius:10px;background:var(--kp-ol-bg);border:0.5px solid var(--kp-ol-border);box-shadow:0 4px 16px var(--kp-ol-shadow);backdrop-filter:blur(10px);-webkit-backdrop-filter:blur(10px);display:flex;flex-direction:column;gap:12px;font-family:"Segoe UI",system-ui,-apple-system,sans-serif;opacity:0;transform:translateX(12px);pointer-events:none;transition:opacity 160ms cubic-bezier(.2,0,0,1),transform 160ms cubic-bezier(.2,0,0,1)}
.kp-outline-card.is-open{opacity:1;transform:translateX(0);pointer-events:auto}
.kp-outline-title{margin:0;font-size:13.5px;font-weight:600;line-height:1.35;color:var(--kp-ol-ink);display:-webkit-box;-webkit-line-clamp:2;-webkit-box-orient:vertical;overflow:hidden}
.kp-outline-tree-label{font-size:10.5px;font-weight:600;letter-spacing:.08em;text-transform:uppercase;color:var(--kp-ol-muted);line-height:1.2}
.kp-outline-list{list-style:none;margin:0;padding:0;max-height:340px;overflow-y:auto;display:flex;flex-direction:column;gap:3px}
.kp-outline-empty{font-size:12px;color:var(--kp-ol-muted);margin:0}
.kp-outline-item{display:flex;align-items:center;gap:5px;width:100%;box-sizing:border-box;padding:4px 6px;border:0;border-radius:5px;background:transparent;color:var(--kp-ol-muted);font:400 12.5px/1.4 "Segoe UI",system-ui,-apple-system,sans-serif;text-align:left;text-decoration:none;cursor:pointer;transition:background-color 120ms cubic-bezier(.2,0,0,1),color 120ms cubic-bezier(.2,0,0,1)}
.kp-outline-item:hover,.kp-outline-item:focus-visible{background:var(--kp-ol-hover);color:var(--kp-ol-ink);outline:none}
.kp-outline-item.is-active{color:var(--kp-ol-ink);font-weight:600}
.kp-outline-branch{font-family:Consolas,"SFMono-Regular",ui-monospace,monospace;font-size:11px;opacity:.55;flex-shrink:0}
.kp-outline-item.is-active .kp-outline-branch{opacity:1}
.kp-outline-text{overflow:hidden;text-overflow:ellipsis;white-space:nowrap;min-width:0;flex:1}
.kp-outline-prog{display:flex;flex-direction:column;gap:8px;padding-top:4px}
.kp-outline-prog-row{display:flex;align-items:center;gap:10px}
.kp-outline-track{position:relative;flex:1;height:8px;border-radius:2px;overflow:hidden;background:var(--kp-ol-track);background-image:repeating-linear-gradient(125deg,transparent 0 4px,var(--kp-ol-hatch) 4px 5px)}
.kp-outline-fill{height:100%;width:0%;min-width:3px;border-radius:1.5px;background:var(--kp-ol-ink);transition:width 80ms linear}
.kp-outline-pct{font-family:Consolas,"SFMono-Regular",ui-monospace,monospace;font-size:11.5px;font-weight:500;color:var(--kp-ol-sec);white-space:nowrap}
.kp-outline-read{font-family:Consolas,"SFMono-Regular",ui-monospace,monospace;font-size:11px;letter-spacing:.06em;color:var(--kp-ol-muted)}
@media(prefers-reduced-motion:reduce){.kp-outline-card,.kp-outline-btn,.kp-outline-item,.kp-outline-fill{transition:none!important;transform:none!important}}
@media(max-width:640px){.kp-outline-actions{top:12px;right:12px}.kp-outline-card{top:52px;right:12px;width:min(244px,calc(100vw - 24px))}}
</style>
<div class="kp-outline-actions" id="kp-outline-actions" role="toolbar" aria-label="` + outlineLabel + `">
<button type="button" class="kp-outline-btn" id="kp-outline-more" title="` + moreLabel + `" aria-label="` + moreLabel + `"><svg viewBox="0 0 24 24" aria-hidden="true"><circle cx="12" cy="12" r="1"/><circle cx="19" cy="12" r="1"/><circle cx="5" cy="12" r="1"/></svg></button>
<button type="button" class="kp-outline-btn" id="kp-outline-toggle" title="` + outlineLabel + `" aria-label="` + outlineLabel + `" aria-controls="kp-outline-card" aria-expanded="false"><svg viewBox="0 0 24 24" aria-hidden="true"><path d="M8 6h13M8 12h13M8 18h13M3 6h.01M3 12h.01M3 18h.01"/></svg></button>
<button type="button" class="kp-outline-btn" id="kp-outline-tabs" title="` + tabsLabel + `" aria-label="` + tabsLabel + `"><svg viewBox="0 0 24 24" aria-hidden="true"><rect width="18" height="18" x="3" y="3" rx="2"/><path d="M15 3v18"/></svg></button>
</div>
<aside class="kp-outline-card" id="kp-outline-card" aria-label="` + treeLabel + `">
<div class="kp-outline-title">` + safeTitle + `</div>
<div class="kp-outline-tree-label">` + treeLabel + `</div>
<ul class="kp-outline-list" id="kp-outline-list"></ul>
<div class="kp-outline-prog">
<div class="kp-outline-prog-row"><div class="kp-outline-track"><div class="kp-outline-fill" id="kp-outline-fill"></div></div><span class="kp-outline-pct" id="kp-outline-pct">00%</span></div>
<div class="kp-outline-read">` + minReadLabel + `</div>
</div>
</aside>
<script>(function(){
var card=document.getElementById("kp-outline-card");
var toggle=document.getElementById("kp-outline-toggle");
var list=document.getElementById("kp-outline-list");
var fill=document.getElementById("kp-outline-fill");
var pctEl=document.getElementById("kp-outline-pct");
if(!card||!toggle||!list)return;
var root=document.querySelector("article")||document.querySelector("main")||document.body;
var raw=Array.prototype.slice.call(root.querySelectorAll("h1,h2,h3,h4"));
var headings=[];
for(var i=0;i<raw.length;i++){
  var el=raw[i];
  if(el.closest&&el.closest("#kp-outline-card"))continue;
  if(i===0&&el.tagName==="H1")continue;
  var txt=(el.textContent||"").trim();
  if(!txt)continue;
  if(!el.id)el.id="kp-sec-"+headings.length;
  headings.push({el:el,id:el.id,level:parseInt(el.tagName.slice(1),10)||2,title:txt});
}
var minLv=6;
for(var j=0;j<headings.length;j++){if(headings[j].level<minLv)minLv=headings[j].level;}
var items=[];
var reduceMotion=window.matchMedia&&window.matchMedia("(prefers-reduced-motion: reduce)").matches;
if(headings.length===0){
  var empty=document.createElement("li");
  empty.className="kp-outline-empty";
  empty.textContent=` + fmt.Sprintf("%q", emptyLabel) + `;
  list.appendChild(empty);
}else{
  for(var k=0;k<headings.length;k++){
    (function(h){
      var li=document.createElement("li");
      var a=document.createElement("a");
      a.className="kp-outline-item";
      a.href="#"+h.id;
      a.title=h.title;
      var indent=Math.max(0,Math.min(36,(h.level-minLv)*12));
      a.style.paddingLeft=(4+indent)+"px";
      var br=document.createElement("span");
      br.className="kp-outline-branch";
      br.textContent="\u2514";
      var tx=document.createElement("span");
      tx.className="kp-outline-text";
      tx.textContent=h.title;
      a.appendChild(br);
      a.appendChild(tx);
      a.addEventListener("click",function(ev){
        ev.preventDefault();
        h.el.scrollIntoView({behavior:reduceMotion?"auto":"smooth",block:"start"});
        if(history&&history.replaceState)history.replaceState(null,"","#"+h.id);
      });
      li.appendChild(a);
      list.appendChild(li);
      items.push(a);
    })(headings[k]);
  }
}
function setOpen(v){
  card.classList.toggle("is-open",v);
  toggle.setAttribute("aria-expanded",v?"true":"false");
}
toggle.addEventListener("click",function(){setOpen(!card.classList.contains("is-open"));});
if(headings.length>0&&window.innerWidth>=1160){setOpen(true);}
var raf=0;
function sync(){
  raf=0;
  var doc=document.documentElement;
  var maxY=Math.max(0,(doc.scrollHeight||0)-window.innerHeight);
  var y=window.scrollY||doc.scrollTop||0;
  var p=maxY>0?Math.max(0,Math.min(1,y/maxY)):1;
  var pct=Math.round(p*100);
  if(fill)fill.style.width=pct+"%";
  if(pctEl)pctEl.textContent=(pct<10?"0":"")+pct+"%";
  if(headings.length===0)return;
  var active=0;
  if(maxY>0&&y>=maxY-8){active=headings.length-1;}
  else{
    for(var m=0;m<headings.length;m++){
      if(headings[m].el.getBoundingClientRect().top<=72){active=m;}
      else break;
    }
  }
  for(var n=0;n<items.length;n++){items[n].classList.toggle("is-active",n===active);}
}
function onScroll(){if(!raf)raf=requestAnimationFrame(sync);}
window.addEventListener("scroll",onScroll,{passive:true});
window.addEventListener("resize",onScroll,{passive:true});
sync();
})();</script>`

	lower := strings.ToLower(page)
	if pos := strings.LastIndex(lower, "</body>"); pos >= 0 {
		return page[:pos] + snippet + page[pos:]
	}
	return page + snippet
}
