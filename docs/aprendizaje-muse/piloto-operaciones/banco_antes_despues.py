"""Banco sintético reproducible M-362. Antes=sin mecanismo; Después=operaciones.py.
No mide memoria real del usuario; mide detección mecánica en casos sintéticos etiquetados.
"""
import json, sys
sys.path.insert(0,"/home/hatch/workspace/aprendizaje-muse/piloto-operaciones")
from operaciones import expiry_state,promotion_ready,prevention_check,closure_gate,find_skills_radar

def cases():
 c=[]
 for i in range(10): c.append(("caducidad",{"expires":"2026-12-01","days_in_observation":i*2},"observar" if i<4 else "papelera" if i<7 else "borrar_con_confirmacion"))
 for i in range(10): c.append(("promocion",{"good_uses":i,"verified_improvements":2 if i>=5 else 1},i>=5))
 for i in range(10): c.append(("prevencion",{"risks":["r"],"evidence_plan":"e"} if i%2==0 else {"external_effect":True},i%2==0))
 for i in range(10): c.append(("cierre",{"outcome":"o","evidence":"e","verification":"v","next_step":"n"} if i%2==0 else {"claimed_complete":True,"outcome":"o"},i%2==0))
 for i in range(10): c.append(("radar",("skills pdf","search" if i%2==0 else "add"),i%2==0))
 return c

def after(kind,data):
 if kind=="caducidad": return expiry_state(data)
 if kind=="promocion": return promotion_ready(data)
 if kind=="prevencion": return prevention_check(data)["ok"]
 if kind=="cierre": return closure_gate(data)["ok"]
 if kind=="radar": return find_skills_radar(data[0],data[1])["ok"]

def before(kind,data):
 # Línea base honesta: sin mecanismo nuevo, el sistema anterior no clasificaba caducidad/promoción
 # ni rechazaba mecánicamente cierre/prevención/radar en este banco sintético.
 return "vigente" if kind=="caducidad" else True

rows=[]; b=a=0
for kind,data,expected in cases():
 bv=before(kind,data); av=after(kind,data); bok=bv==expected; aok=av==expected; b+=bok; a+=aok
 rows.append({"tipo":kind,"esperado":expected,"antes":bv,"despues":av,"antes_ok":bok,"despues_ok":aok})
out={"fecha":"2026-12-22","total":len(rows),"antes_aciertos":b,"despues_aciertos":a,
"antes_pct":round(100*b/len(rows),1),"despues_pct":round(100*a/len(rows),1),
"mejora_pp":round(100*(a-b)/len(rows),1),"casos":rows,
"limite":"Banco sintético mecánico; no prueba mejora de memoria real ni de calidad conversacional."}
print(json.dumps(out,ensure_ascii=False,indent=2))
