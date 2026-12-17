package main
import ("net/http/httptest";"os";"strings";"testing")
func TestDemo(t *testing.T){rep,err:=Assess(demoInput());if err!=nil{t.Fatal(err)};if rep.Overall!=37.9||rep.Worst!="River Intake"||rep.Sources[0].Level!="green"||rep.Sources[2].Score!=54.8{t.Fatalf("%+v",rep)}}
func TestValidation(t *testing.T){if _,err:=Assess(Input{});err==nil{t.Fatal("empty")};if _,err:=Assess(Input{[]Source{{"X",101,0,0,0}}});err==nil{t.Fatal("range")}}
func TestGraficoDeterministic(t *testing.T){if graficoSVG()!=graficoSVG()||!strings.Contains(graficoSVG(),"River Intake"){t.Fatal("grafico")}}
func TestTrilingual(t *testing.T){for _,s:=range []string{`"en":`,`"pt":`,`"es":`,"data-lang","localStorage","ara1048-lang"}{if !strings.Contains(pageHTML,s){t.Fatal(s)}}
 for _,k:=range []string{`"title":`,`"hero":`,`"prevention":`,`"contamination":`}{if strings.Count(pageHTML,k)!=3{t.Fatalf("key %s count %d",k,strings.Count(pageHTML,k))}}
 for _,f:=range []string{"README.md","README.pt-BR.md","README.es.md"}{b,err:=os.ReadFile(f);if err!=nil{t.Fatal(err)};if !strings.Contains(string(b),"README.pt-BR.md")||!strings.Contains(string(b),"README.es.md"){t.Fatal(f)}}}
func TestHealth(t *testing.T){rec:=httptest.NewRecorder();handler().ServeHTTP(rec,httptest.NewRequest("GET","/api/health",nil));if rec.Code!=200||!strings.Contains(rec.Body.String(),`"porta":10480`){t.Fatal(rec.Body.String())}}
