# Plan genérico: llevar patrones de explorador rápido a agente y sistema liviano

La ruta segura es por capas: primero conocimiento del agente, luego módulo de archivos acotado en el agente, después sistema operativo con pin/manifiesto/ISO coherentes y prueba de arranque, y aparte prueba portable en Windows. No se copia un explorador gráfico completo dentro de un agente liviano ni se mete un paquete glibc en un sistema Alpine. Cada capa exige pruebas, rollback y verificación en destino antes de publicar o redesplegar.
