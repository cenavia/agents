---
name: go-quality-gates
description: Ejecutar controles de compilación, formato, pruebas, vulnerabilidades y revisión final Go.
---
# Quality gates
Desde módulo autorizado ejecuta `bash /ruta/al/plugin/scripts/quality-gates.sh`. No instales herramientas automáticamente. Si falta una herramienta requerida, reporta el gate como bloqueado. Revisa criterios de aceptación, seguridad, cobertura de reglas de negocio, contrato API y git diff. No confundas cobertura con corrección. No declares listo si fallan gates. Para módulos múltiples ejecuta por módulo. En repos existentes diferencia fallos previos de regresiones.
