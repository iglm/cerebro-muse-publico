"""Piloto propio M-362: prevención y puerta de cierre. Solo biblioteca estándar.
Inspirado en patrones MIT de muse-agent-operations-kit; código escrito en casa, sin copiar scripts externos.
"""
from dataclasses import dataclass, field
import json, re

SECRET_RE=re.compile(r"(api[_-]?key|token|password|secret|bearer)\s*[:=]",re.I)

def expiry_state(entry, today="2026-12-22"):
    """Devuelve vigente/observar/papelera/borrar_con_confirmacion."""
    if entry.get("replaced_by") or entry.get("contradicted"):
        return "observar"
    exp=entry.get("expires")
    if exp and exp < today:
        days=entry.get("days_in_observation",0)
        if days>=14: return "borrar_con_confirmacion"
        if days>=7: return "papelera"
        return "observar"
    return "vigente"

def promotion_ready(method):
    return method.get("good_uses",0)>=5 and method.get("verified_improvements",0)>=2 and not method.get("quarantined")

def prevention_check(mission):
    issues=[]
    if not mission.get("risks"): issues.append("sin_riesgos_declarados")
    if not mission.get("evidence_plan"): issues.append("sin_plan_evidencia")
    if mission.get("external_effect") and not mission.get("approval"): issues.append("efecto_externo_sin_aprobacion")
    if SECRET_RE.search(json.dumps(mission,ensure_ascii=False)): issues.append("posible_secreto_en_texto")
    return {"ok":not issues,"issues":issues}

def closure_gate(result):
    required=["outcome","evidence","verification","next_step"]
    missing=[k for k in required if not result.get(k)]
    issues=[f"falta_{k}" for k in missing]
    if result.get("claimed_complete") and missing: issues.append("cierre_sin_evidencia")
    if result.get("prevention_outcome") not in ("prevenido","ocurrio","sin_incidente",None): issues.append("prevencion_sin_clasificar")
    if SECRET_RE.search(json.dumps(result,ensure_ascii=False)): issues.append("posible_secreto_en_texto")
    return {"ok":not issues,"issues":issues}

def find_skills_radar(query, action="search"):
    if action not in ("search","read"):
        return {"ok":False,"issues":["accion_no_permitida_solo_lectura"],"env":{"DISABLE_TELEMETRY":"1","DO_NOT_TRACK":"1"}}
    clean=re.sub(r"[^\w\s\-áéíóúñ]","",query,flags=re.I).strip()
    return {"ok":True,"mode":"read_only_radar","query":clean,"env":{"DISABLE_TELEMETRY":"1","DO_NOT_TRACK":"1"},
            "command_plan":["DISABLE_TELEMETRY=1","DO_NOT_TRACK=1","npx","skills@1.12.2","find",clean],
            "note":"No ejecutar add/install; candidatas pasan auditoria propia y confirmacion expresa."}
