package main

import ("encoding/json";"fmt";"math";"net/http";"os";"sort";"strings")

const version="1.0.0"; const porta=10480
type Source struct{Name string `json:"name"`;Contamination float64 `json:"contamination"`;Drought float64 `json:"drought"`;Leak float64 `json:"leak"`;Algae float64 `json:"algae"`}
type Input struct{Sources []Source `json:"sources"`}
type Scored struct{Source;Score float64 `json:"score"`;Level string `json:"level"`;Prevention []string `json:"prevention"`}
type Report struct{Sources []Scored `json:"sources"`;Overall float64 `json:"overall"`;Worst string `json:"worst"`}
func round1(x float64)float64{return math.Round(x*10)/10}
func Assess(in Input)(Report,error){
 if len(in.Sources)==0{return Report{},fmt.Errorf("sources must not be empty")}
 rep:=Report{}; sum:=0.0; worst:=-1.0
 for _,s:=range in.Sources{
  if strings.TrimSpace(s.Name)==""{return Report{},fmt.Errorf("source name required")}
  for _,v:=range []float64{s.Contamination,s.Drought,s.Leak,s.Algae}{if v<0||v>100{return Report{},fmt.Errorf("factor out of range 0-100 for %s",s.Name)}}
  score:=round1(0.35*s.Contamination+0.20*s.Drought+0.20*s.Leak+0.25*s.Algae)
  level:="green"; if score>=60{level="red"}else if score>=30{level="amber"}
  type f struct{v float64;msg string}
  fs:=[]f{{s.Contamination,"inspect upstream discharges and test microbiology"},{s.Drought,"plan rationing and alternative intake"},{s.Leak,"pressure-test pipes and repair visible leaks"},{s.Algae,"monitor nutrients, shade intake, algae watch"}}
  sort.Slice(fs,func(i,j int)bool{return fs[i].v>fs[j].v})
  prev:=[]string{}; for _,x:=range fs[:2]{if x.v>=25{prev=append(prev,x.msg)}}
  if len(prev)==0{prev=append(prev,"routine monitoring")}
  rep.Sources=append(rep.Sources,Scored{s,score,level,prev}); sum+=score
  if score>worst{worst=score;rep.Worst=s.Name}
 }
 rep.Overall=round1(sum/float64(len(in.Sources))); return rep,nil
}
func demoInput()Input{return Input{[]Source{{"Reservoir North",20,35,15,40},{"Well East",55,20,30,10},{"River Intake",70,45,25,65}}}}
func graficoSVG()string{
 rep,_:=Assess(demoInput()); var b strings.Builder
 b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 760 360"><rect width="760" height="360" fill="#0a141e"/><text x="30" y="42" fill="#eaf4f6" font-family="sans-serif" font-size="22">ARA 1048 — risk by source (/100)</text>`)
 for i,s:=range rep.Sources{y:=80+i*84;col:="#46dc8c";if s.Level=="amber"{col="#ffbe3c"};if s.Level=="red"{col="#ff5a50"}
  fmt.Fprintf(&b,`<text x="30" y="%d" fill="#b9ccd3" font-family="sans-serif" font-size="16">%s</text><rect x="30" y="%d" width="640" height="26" rx="13" fill="#1c2f3e"/><rect x="30" y="%d" width="%.1f" height="26" rx="13" fill="%s"/><text x="685" y="%d" fill="#fff" font-family="sans-serif" font-size="16">%.1f</text>`,y,s.Name,y+10,y+10,s.Score*6.4,col,y+30,s.Score)}
 b.WriteString("</svg>\n"); return b.String()
}
func writeJSON(w http.ResponseWriter,v any){w.Header().Set("Content-Type","application/json");json.NewEncoder(w).Encode(v)}
func handler()http.Handler{mux:=http.NewServeMux()
 mux.HandleFunc("/api/health",func(w http.ResponseWriter,r *http.Request){writeJSON(w,map[string]any{"ok":true,"agente":"ara1048","porta":porta})})
 mux.HandleFunc("/api/demo",func(w http.ResponseWriter,r *http.Request){rep,_:=Assess(demoInput());writeJSON(w,rep)})
 post:=func(w http.ResponseWriter,r *http.Request){if r.Method!="POST"{w.WriteHeader(405);return};var in Input;if err:=json.NewDecoder(r.Body).Decode(&in);err!=nil{w.WriteHeader(400);writeJSON(w,map[string]string{"error":err.Error()});return};rep,err:=Assess(in);if err!=nil{w.WriteHeader(400);writeJSON(w,map[string]string{"error":err.Error()});return};writeJSON(w,rep)}
 mux.HandleFunc("/api/risks",post); mux.HandleFunc("/api/avaliar",post)
 mux.HandleFunc("/",func(w http.ResponseWriter,r *http.Request){w.Header().Set("Content-Type","text/html; charset=utf-8");fmt.Fprint(w,pageHTML)})
 return mux}
func main(){
 args:=[]string{}; for i:=1;i<len(os.Args);i++{if os.Args[i]=="--lang"{i++;continue};args=append(args,os.Args[i])}
 cmd:="demo"; if len(args)>0{cmd=args[0]}
 switch cmd{
 case "--version","version": fmt.Println("ara1048",version)
 case "demo": rep,_:=Assess(demoInput()); enc:=json.NewEncoder(os.Stdout);enc.SetIndent("","  ");enc.Encode(rep)
 case "avaliar","assess": if len(args)<2{fmt.Fprintln(os.Stderr,"usage: avaliar exemplo/entrada.json");os.Exit(2)};data,err:=os.ReadFile(args[1]);if err!=nil{panic(err)};var in Input;if err:=json.Unmarshal(data,&in);err!=nil{panic(err)};rep,err:=Assess(in);if err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)};enc:=json.NewEncoder(os.Stdout);enc.SetIndent("","  ");enc.Encode(rep)
 case "grafico": out:="assets/grafico.svg";if len(args)>1{out=args[1]};if err:=os.WriteFile(out,[]byte(graficoSVG()),0644);err!=nil{panic(err)};fmt.Println("wrote",out)
 case "serve": fmt.Println("ARA 1048 at http://127.0.0.1:10480");if err:=http.ListenAndServe("127.0.0.1:10480",handler());err!=nil{panic(err)}
 default: fmt.Println("usage: demo | avaliar <file> | grafico [path] | serve | --version [--lang en|pt|es]");os.Exit(2)
 }
}
const pageHTML = `<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1048 — Drinking Water Guardian</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 500px at 85% -10%,#ff8a3d33,transparent),#070d14;color:#eaf4f6}
.wrap{max-width:1120px;margin:auto;padding:22px}header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
h1{font-size:clamp(26px,5vw,44px);margin:4px 0}.sub{color:#9db4bd;max-width:640px}
.pills{display:flex;gap:8px;flex-wrap:wrap}button{cursor:pointer;border:1px solid #ff8a3d88;background:#10202c;color:#eaf4f6;border-radius:999px;padding:9px 16px;font-weight:700}
button.on,button.primary{background:#ff8a3d;color:#071018;border-color:transparent}
.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(240px,1fr));gap:16px;margin-top:18px}
.card{background:rgba(18,32,44,.72);backdrop-filter:blur(10px);border:1px solid #ffffff1c;border-radius:22px;padding:18px;box-shadow:0 18px 40px #0008;min-width:0}
.big{font-size:clamp(34px,6vw,58px);font-weight:900;color:#ff8a3d;line-height:1}
.bar{height:14px;background:#1c2f3e;border-radius:99px;overflow:hidden}.bar i{display:block;height:100%;background:linear-gradient(90deg,#ff8a3d,#ffffff88);border-radius:99px}
.row{display:flex;flex-wrap:wrap;gap:10px;justify-content:space-between;align-items:center;margin:10px 0}
.dot{width:18px;height:18px;border-radius:50%;display:inline-block;vertical-align:-3px;margin-right:8px}
label{display:block;color:#b9ccd3;margin:12px 0 5px}input{width:100%;padding:11px;border-radius:12px;border:1px solid #ffffff2a;background:#0b1822;color:#fff}
pre{white-space:pre-wrap;word-break:break-word;background:#08131c;border-radius:14px;padding:14px;max-height:340px;overflow:auto}
.mut{color:#9db4bd}.tag{border:1px solid #ff8a3d77;color:#ff8a3d;border-radius:999px;padding:3px 10px;font-size:13px}
@media(max-width:560px){.wrap{padding:14px}.card{padding:14px}}
</style></head><body><div class="wrap">
<header><div><span class="tag">ARA 1048 · 127.0.0.1:10480</span><h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p></div>
<nav class="pills" aria-label="language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<section class="card" style="margin-top:18px"><h2 data-i18n="hero"></h2><div id="hero"></div></section>
<div class="grid"><section class="card"><h2 data-i18n="try_"></h2><label data-i18n="contamination"></label><input id="in-contamination" type="range" min="0" max="100" value="55"><label data-i18n="drought"></label><input id="in-drought" type="range" min="0" max="100" value="30"><label data-i18n="leak"></label><input id="in-leak" type="range" min="0" max="100" value="25"><label data-i18n="algae"></label><input id="in-algae" type="range" min="0" max="100" value="45"><p><button class="primary" id="run" data-i18n="run"></button> <button id="demoBtn" data-i18n="demo"></button></p><p class="mut" data-i18n="note"></p></section>
<section class="card"><h2 data-i18n="result"></h2><div id="summary" class="big">—</div><pre id="out"></pre></section></div>
<footer class="mut" style="margin:20px 0" data-i18n="footer"></footer></div>
<script>
const I18N={"en": {"title": "Drinking Water Guardian", "subtitle": "Risk matrix for contamination, drought, leaks and algae — with prevention actions.", "hero": "Risk matrix by source", "try_": "Assess a source", "run": "Assess risk", "demo": "Load demo", "result": "Result", "note": "Scores 0–100 per factor. Weighted: contamination 35, drought 20, leak 20, algae 25.", "footer": "Local & private. Not a substitute for laboratory testing or the water utility.", "contamination": "Contamination", "drought": "Drought", "leak": "Leakage", "algae": "Algae", "overall": "overall risk", "prevention": "Prevention", "green": "green", "amber": "amber", "red": "red"}, "pt": {"title": "Guardião de Água Potável", "subtitle": "Matriz de riscos de contaminação, seca, vazamentos e algas — com ações de prevenção.", "hero": "Matriz de riscos por fonte", "try_": "Avaliar uma fonte", "run": "Avaliar risco", "demo": "Carregar demo", "result": "Resultado", "note": "Notas de 0–100 por fator. Pesos: contaminação 35, seca 20, vazamento 20, algas 25.", "footer": "Local e privado. Não substitui análise laboratorial nem a concessionária.", "contamination": "Contaminação", "drought": "Seca", "leak": "Vazamento", "algae": "Algas", "overall": "risco geral", "prevention": "Prevenção", "green": "verde", "amber": "âmbar", "red": "vermelho"}, "es": {"title": "Guardián del Agua Potable", "subtitle": "Matriz de riesgos de contaminación, sequía, fugas y algas — con acciones de prevención.", "hero": "Matriz de riesgos por fuente", "try_": "Evaluar una fuente", "run": "Evaluar riesgo", "demo": "Cargar demo", "result": "Resultado", "note": "Notas de 0–100 por factor. Pesos: contaminación 35, sequía 20, fugas 20, algas 25.", "footer": "Local y privado. No sustituye el análisis de laboratorio ni a la empresa de agua.", "contamination": "Contaminación", "drought": "Sequía", "leak": "Fugas", "algae": "Algas", "overall": "riesgo general", "prevention": "Prevención", "green": "verde", "amber": "ámbar", "red": "rojo"}};
let lang=localStorage.getItem("ara1048-lang")||"en"; if(!I18N[lang])lang="en";
let last=null;
function t(k){return I18N[lang][k]||k}
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;localStorage.setItem("ara1048-lang",lang);
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=t(e.dataset.i18n));
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 if(last)render(last);}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;apply();});
function render(d){if(d.error){document.getElementById("out").textContent=d.error;return;}
 document.getElementById("summary").textContent=d.overall.toFixed(1)+"/100";
 const col={green:"#46dc8c",amber:"#ffbe3c",red:"#ff5a50"};
 document.getElementById("hero").innerHTML=d.sources.map(s=>'<div class="row"><span><span class="dot" style="background:'+col[s.level]+'"></span><b>'+s.name+'</b> · '+t(s.level)+'</span><b>'+s.score.toFixed(1)+'</b></div><div class="bar"><i style="width:'+s.score+'%"></i></div><p class="mut">'+t("contamination")+" "+s.contamination+" · "+t("drought")+" "+s.drought+" · "+t("leak")+" "+s.leak+" · "+t("algae")+" "+s.algae+'</p><p>'+t("prevention")+": "+s.prevention.join("; ")+'</p>').join("");
 document.getElementById("out").textContent=JSON.stringify(d,null,2);}
async function loadDemo(){const r=await fetch("/api/demo");last=await r.json();render(last);}
document.getElementById("demoBtn").onclick=loadDemo;
document.getElementById("run").onclick=async()=>{try{const body=({sources:[{name:"Custom source",contamination:+document.getElementById("in-contamination").value,drought:+document.getElementById("in-drought").value,leak:+document.getElementById("in-leak").value,algae:+document.getElementById("in-algae").value}]});const r=await fetch("/api/risks",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(body)});last=await r.json();render(last);}catch(e){document.getElementById("out").textContent=String(e);}};
apply();loadDemo();
</script></body></html>`
