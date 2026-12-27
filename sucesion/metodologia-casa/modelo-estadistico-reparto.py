#!/usr/bin/env python3
"""Evalúa si el reparto por presión de vencimiento es el indicado.
Compara contra reparto proporcional simple y reparto igualitario con
simulación Monte Carlo de quema diaria, midiendo cuota desperdiciada
por vencimiento y cierres esperados."""
import random, statistics
random.seed(20261227)
# cuenta: libre %, horas al reinicio
cuentas={'Muse 9':(82,19.6),'Muse 7':(26,8.1),'Muse 10':(70,43.9),'Muse 8':(91,116.1),'Muse 6':(99,158.7)}
def pesos(modo):
    if modo=='presion': w={k:v[0]/v[1] for k,v in cuentas.items()}
    elif modo=='proporcional': w={k:v[0] for k,v in cuentas.items()}
    else: w={k:1 for k in cuentas}
    t=sum(w.values()); return {k:v/t for k,v in w.items()}
def simula(modo,demanda=120,corridas=4000):
    p=pesos(modo); desperdicios=[]; cierres=[]
    for _ in range(corridas):
        # demanda total de trabajo en puntos de cuota, con ruido
        d=max(0,random.gauss(demanda,25))
        desperdicio=0; cierre=0
        for k,(libre,horas) in cuentas.items():
            asignado=d*p[k]
            # capacidad real antes de vencer: quema máx ~6 puntos/hora con subagentes
            capacidad=min(libre,6*horas*random.uniform(0.7,1.3))
            usado=min(asignado,capacidad)
            cierre+=usado
            # libre no usado que vence en ventana corta se desperdicia
            if horas<=48: desperdicio+=max(0,libre-usado)
        desperdicios.append(desperdicio); cierres.append(cierre)
    return statistics.mean(desperdicios),statistics.mean(cierres)
for modo in ['presion','proporcional','igualitario']:
    desp,cierre=simula(modo)
    print(modo,'desperdicio_medio',round(desp,1),'cierre_medio',round(cierre,1),'pesos',{k:round(v*100,1) for k,v in pesos(modo).items()})
