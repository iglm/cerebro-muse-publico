# Política anti-basura: rotación de respaldos y presupuesto

**Español · [English](politica-anti-basura-rotacion-respaldos.en.md)**

Los respaldos con marca de tiempo sin poda crecen infinito: en un
caso real llegaron a 428 archivos y ~347 MB frente a una cola viva
de ~1,2 MB. Regla: conservar 20 recientes + 1 diario por 14 días +
1 semanal por 8 semanas; el exceso se archiva comprimido con
manifiesto SHA-256 re-leído y verificado antes de retirar
originales. La poda corre tras cada guardado y es configurable por
entorno. Un chequeo semanal de tamaños con umbrales avisa solo si
algo se supera; dentro de presupuesto, silencio. Nunca se borra la
única copia ni el archivo vivo.
