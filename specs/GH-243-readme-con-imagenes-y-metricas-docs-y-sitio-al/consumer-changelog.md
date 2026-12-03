# Changelog para consumidores: GH-243

## Resumen

**No rompe compatibilidad.** `bflow stats --json` suma un campo nuevo, `done_at`, en cada tarea que está en done. Los campos existentes no cambian de nombre ni de forma; los parsers que ignoran claves desconocidas no necesitan cambios.

## Qué cambia

**Antes:** cada objeto de tarea en `bflow stats --json` traía `id`, `phase`, `phases`, `agent_ns`, `human_ns`, `blocked_ns`, `total_ns`, `rejections`, `rounds`, `decisions`, `splits`, `tokens`, `tokens_available` y, si aplica, `closed_outside`.

**Ahora:** además trae `done_at` cuando la fase actual de la tarea es done:

- Valor: marca de tiempo (RFC 3339) del evento que dejó la tarea en done. No es la hora en que corriste el comando.
- Tarea que no está en done (abierta, en curso o reabierta después de cerrarse): el campo no aparece.
- Tarea cerrada desde fuera de esta copia (`closed_outside` a done): `done_at` toma la marca de ese evento.

## Ejemplo

Antes:

```json
{"id":"GH-101","phase":"done","agent_ns":1200000000000,"human_ns":600000000000,"blocked_ns":0,"total_ns":1800000000000,"rejections":0,"rounds":1,"decisions":2,"splits":0,"tokens":{"input":0,"output":0},"tokens_available":false}
```

Ahora (misma tarea):

```json
{"id":"GH-101","phase":"done","agent_ns":1200000000000,"human_ns":600000000000,"blocked_ns":0,"total_ns":1800000000000,"done_at":"2026-12-02T18:40:11Z","rejections":0,"rounds":1,"decisions":2,"splits":0,"tokens":{"input":0,"output":0},"tokens_available":false}
```

Una tarea abierta no lleva `done_at`:

```json
{"id":"GH-102","phase":"implementing", ...}
```

## Qué tiene que hacer el consumidor

- Nada, si no usa el dato nuevo.
- Si quiere la fecha de cierre, leer `done_at` cuando exista y tratar su ausencia como "no está en done". No asumir que está en todas las tareas.
- Si deserializa con un tipo estricto que rechaza claves nuevas, agregar `done_at` como opcional antes de actualizar bflow.
