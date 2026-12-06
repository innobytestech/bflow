> 🌐 **Idioma / Language:** **Español** · [English](../en/numbers.md)

# Cifras reales de bflow en bflow

Las tareas de este repositorio se hicieron con bflow. Esta página publica lo que midió, tarea por tarea, y cómo reproducirlo. Más abajo, [lo que midió en dos repos de producción](#en-producción-dos-repos-de-un-equipo).

- **Corte:** 2026-12-03
- **Versión de bflow:** `bflow v0.2.1-0.20261203173514-467d87af67bc`
- **Comando:** `bflow stats --json` (la tabla sigue el orden en que lo da `bflow stats`)

## Resumen

90 tareas terminadas (fase `done`). Se excluyen las abiertas y la línea "sin tarea".

| Cifra | Mediana por tarea | Total |
|---|---|---|
| Tiempo total | 49m | 9d19h |
| Tiempo de agente | 17m | 2d14h |
| Tiempo de persona | 18m | 7d2h |
| Tokens nuevos | 241.4k | 34.4M |
| Tokens releídos de caché | 6.1M | 824.8M |

- Tareas con al menos un rechazo en una gate: 26 de 90.
- Tareas con al menos una ronda de calidad: 8 de 90.

## Tabla por tarea

| Tarea | Total | Agente | Persona | Bloqueada | Nuevos | Caché | Llamadas | Rechazos por gate | Rondas |
|---|---|---|---|---|---|---|---|---|---|
| GH-5 | 4m | 2m | 2m | - | 64.1k | 4.2M | 44 | - | - |
| GH-6 | 23m | 10m | 12m | - | 280.2k | 12.2M | 139 | - | - |
| GH-7 | 41m | 24m | 16m | - | 513.5k | 13.0M | 209 | - | - |
| GH-8 | 46m | 24m | 19m | 2m | 545.7k | 15.9M | 231 | - | - |
| GH-11 | 18m | 15m | 3m | - | 161.8k | 2.4M | 78 | - | - |
| GH-12 | 2h22m | 22m | 1h57m | 2m | 396.8k | 9.3M | 186 | - | - |
| GH-13 | 33m | 19m | 14m | - | 634.1k | 12.5M | 169 | - | - |
| GH-14 | 2h21m | 37m | 1h43m | - | 523.5k | 16.1M | 219 | - | - |
| GH-15 | 1h19m | 30m | 49m | - | 458.4k | 8.5M | 251 | walkthrough 1 | - |
| GH-16 | 3h07m | 1h31m | 1h36m | - | 1.3M | 52.2M | 649 | pause 1 · walkthrough 1 | - |
| GH-17 | 27m | 9m | 18m | - | 202.1k | 3.4M | 79 | - | - |
| GH-18 | 1h29m | 28m | 1h01m | - | 542.4k | 10.0M | 171 | spec 1 | - |
| GH-19 | 24m | 13m | 11m | - | 477.7k | 8.3M | 199 | - | - |
| GH-20 | 5h39m | 4h33m | 1h05m | 14s | 832.8k | 21.5M | 327 | walkthrough 1 | - |
| GH-21 | 38m | 31m | 7m | - | 244.8k | 9.2M | 122 | - | - |
| GH-22 | 19m | 8m | 10m | - | 155.8k | 2.5M | 55 | - | - |
| GH-26 | 23m | 9m | 14m | - | 251.9k | 4.5M | 108 | - | - |
| GH-28 | 17m | 8m | 8m | - | 195.2k | 2.6M | 93 | - | 1 |
| GH-29 | 23h07m | 21m | 22h46m | - | 522.3k | 11.8M | 194 | - | - |
| GH-32 | 24m | 12m | 12m | - | 218.1k | 6.8M | 99 | - | - |
| GH-35 | 20m | 13m | 6m | - | 221.2k | 4.8M | 126 | - | - |
| GH-37 | 26m | 6m | 19m | - | 105.5k | 2.2M | 71 | - | - |
| GH-39 | 14m | 6m | 7m | - | 144.3k | 1.8M | 56 | - | - |
| GH-46 | 34m | 23m | 11m | - | 521.6k | 9.6M | 186 | - | - |
| GH-49 | 10m | 5m | 4m | - | 153.6k | 2.2M | 84 | - | - |
| GH-50 | 53m | 27m | 26m | - | 662.0k | 17.0M | 364 | pause 1 · walkthrough 2 | - |
| GH-51 | 59m | 35m | 23m | - | 589.0k | 16.5M | 298 | - | - |
| GH-52 | 33m | 15m | 18m | - | 162.4k | 1.8M | 53 | - | - |
| GH-53 | 51m | 15m | 36m | - | 182.7k | 2.3M | 66 | - | - |
| GH-54 | 24m | 5m | 18m | - | 154.4k | 1.7M | 53 | - | - |
| GH-55 | 23m | 14m | 8m | - | 169.5k | 3.1M | 62 | - | - |
| GH-58 | 1h18m | 22m | 56m | - | 315.5k | 6.3M | 147 | - | 1 |
| GH-59 | 13m | 9m | 3m | - | 221.5k | 3.5M | 125 | walkthrough 1 | - |
| GH-60 | 24m | 14m | 10m | - | 236.9k | 3.8M | 127 | - | - |
| GH-61 | 44h31m | 41m | 43h42m | 7m | 719.1k | 13.8M | 278 | walkthrough 1 | - |
| GH-81 | 3h29m | 11m | 3h18m | - | 261.3k | 9.7M | 130 | - | - |
| GH-84 | 1h37m | 10m | 1h26m | - | 203.7k | 1.9M | 61 | - | - |
| GH-86 | 1h40m | 44m | 56m | - | 506.7k | 11.3M | 168 | - | - |
| GH-87 | 4h06m | 9m | 3h57m | - | 143.7k | 5.6M | 102 | - | - |
| GH-88 | 3h52m | 17m | 3h34m | - | 248.0k | 7.3M | 183 | walkthrough 1 | 1 |
| GH-91 | 14m | 6m | 8m | - | 86.8k | 1.2M | 47 | - | - |
| GH-94 | 2h57m | 18m | 2h39m | - | 393.6k | 22.7M | 200 | walkthrough 1 | - |
| GH-96 | 57m | 34m | 23m | - | 412.0k | 7.7M | 154 | - | - |
| GH-98 | 1h37m | 55m | 41m | - | 534.7k | 14.2M | 204 | - | - |
| GH-99 | 56m | 17m | 39m | - | 217.8k | 3.2M | 82 | - | - |
| GH-100 | 1h04m | 46m | 18m | - | 126.2k | 1.5M | 55 | - | - |
| GH-101 | 12m | 6m | 5m | - | 90.4k | 1.3M | 51 | - | - |
| GH-103 | 14m | 8m | 6m | - | 173.2k | 2.6M | 82 | walkthrough 1 | - |
| GH-108 | 30m | 17m | 10m | 2m | 253.1k | 4.1M | 103 | - | - |
| GH-118 | 7m | 4m | 3m | - | 77.6k | 1.1M | 43 | - | - |
| GH-119 | 20m | 9m | 11m | - | 147.0k | 2.6M | 65 | - | - |
| GH-120 | 13m | 7m | 6m | - | 140.2k | 1.9M | 56 | - | - |
| GH-121 | 43m | 32m | 11m | - | 238.1k | 4.7M | 98 | - | - |
| GH-122 | 16m | 12m | 4m | - | 148.0k | 2.2M | 74 | walkthrough 1 | - |
| GH-128 | 12m | 8m | 4m | - | 117.5k | 1.6M | 52 | - | - |
| GH-129 | 1h47m | 9m | 1h38m | - | 165.6k | 1.9M | 56 | - | - |
| GH-133 | 24m | 15m | 8m | - | 214.6k | 2.4M | 70 | - | - |
| GH-134 | 13m | 9m | 3m | - | 145.2k | 1.9M | 61 | - | - |
| GH-138 | 19m | 11m | 8m | - | 198.0k | 4.4M | 132 | - | - |
| GH-148 | 24m | 13m | 11m | - | 263.1k | 5.6M | 114 | - | - |
| GH-150 | 23m | 7m | 16m | - | 183.5k | 3.3M | 64 | - | - |
| GH-152 | 1h44m | 1h11m | 33m | - | 1.2M | 25.1M | 368 | walkthrough 1 | - |
| GH-153 | 2h10m | 1h24m | 45m | - | 860.0k | 15.8M | 266 | walkthrough 1 | 1 |
| GH-156 | 6h01m | 1h43m | 4h17m | - | 881.5k | 20.6M | 323 | walkthrough 1 | - |
| GH-160 | 1h32m | 1h23m | 9m | - | 278.6k | 11.4M | 118 | walkthrough 1 | - |
| GH-168 | 23m | 17m | 6m | - | 189.5k | 3.2M | 78 | - | - |
| GH-170 | 48m | 16m | 31m | - | 228.2k | 3.9M | 89 | - | - |
| GH-171 | 2h34m | 24m | 15m | 1h54m | 819.7k | 10.6M | 215 | spec 1 | - |
| GH-173 | 18m | 4m | 13m | - | 148.9k | 3.3M | 49 | - | - |
| GH-177 | 3h09m | 2h55m | 13m | - | 226.4k | 4.3M | 88 | - | - |
| GH-186 | 14m | 6m | 7m | - | 167.3k | 10.0M | 69 | - | - |
| GH-188 | 31m | 17m | 13m | - | 180.2k | 16.9M | 105 | repro 1 | - |
| GH-197 | 2h19m | 1h12m | 1h06m | - | 625.4k | 19.5M | 264 | walkthrough 2 | - |
| GH-202 | 6h01m | 1h42m | 4h19m | - | 599.9k | 13.9M | 239 | walkthrough 1 | 1 |
| GH-203 | 6h01m | 1h48m | 4h12m | - | 895.9k | 18.2M | 272 | walkthrough 1 | 1 |
| GH-211 | 6h22m | 5h00m | 1h22m | - | 738.3k | 16.6M | 243 | spec 1 · walkthrough 2 | - |
| GH-212 | 6h23m | 5h08m | 1h14m | - | 1.6M | 41.3M | 460 | walkthrough 1 | 2 |
| GH-213 | 13h05m | 58m | 12h06m | - | 896.7k | 23.0M | 321 | - | 1 |
| GH-214 | 6h23m | 4h44m | 1h38m | - | 794.8k | 19.3M | 231 | walkthrough 1 | - |
| GH-216 | 6h23m | 45m | 5h37m | - | 381.2k | 7.9M | 118 | walkthrough 1 | - |
| GH-224 | 1h04m | 16m | 47m | - | 188.3k | 3.1M | 72 | - | - |
| GH-226 | 27m | 14m | 12m | - | 187.3k | 3.6M | 79 | - | - |
| GH-228 | 53m | 23m | 30m | - | 229.1k | 4.4M | 83 | - | - |
| GH-229 | 1h21m | 58m | 23m | - | 337.0k | 6.0M | 147 | - | - |
| GH-231 | 1h04m | 33m | 31m | - | 420.4k | 8.8M | 145 | walkthrough 1 | - |
| GH-234 | 40m | 19m | 21m | - | 184.4k | 3.3M | 78 | - | - |
| GH-235 | 16h18m | 1h47m | 14h31m | 31s | 1.3M | 33.1M | 388 | walkthrough 1 | - |
| GH-239 | 2h02m | 51m | 48m | 23m | 303.5k | 7.3M | 144 | - | - |
| GH-240 | 9h57m | 31m | 9h26m | - | 219.1k | 7.9M | 114 | - | - |
| LOCAL-1 | 2h06m | 1h27m | 25m | 13m | 634.3k | 17.5M | 225 | - | - |

## Notas

- **Total:** tiempo de reloj desde que la tarea empieza hasta que termina; es agente + persona + bloqueada.
- **Agente:** tiempo en que un agente trabajaba.
- **Persona:** tiempo de reloj con la tarea esperando en una gate. Incluye noches y fines de semana, por eso hay tareas de días con minutos de agente.
- **Bloqueada:** tiempo en estado bloqueado.
- **Nuevos:** input + output + escritura de caché. **Caché:** tokens releídos de caché, que se cuentan aparte porque sumarlos a lo nuevo exagera el costo.
- **Rechazos por gate** y **Rondas** salen de los eventos de la tarea. "-" significa que no hubo (o que el dato no existe), nunca que se midió cero.
- **Mediana:** unas pocas tareas largas (esperas de varios días) dominan el total; la mediana describe la tarea típica. Las medianas y totales se calcularon con los valores sin redondear de `bflow stats --json`; las celdas de la tabla están redondeadas, así que recalcular a mano puede diferir en la última cifra.
- **No hay comparación con/sin bflow.** Nadie hizo estas mismas tareas sin bflow; estas cifras describen cómo trabaja bflow, no cuánto ahorra frente a otra forma de trabajar.
- Los datos crudos (el log de cada tarea) no se versionan; esta tabla es la copia publicada del corte.

## En producción: dos repos de un equipo

Un equipo usa bflow en su backend (Go con PostgreSQL) y en su frontend (Angular). Esto es lo que midió, sin nombres de tareas ni de personas.

- **Corte:** 2026-11-30
- **Backend:** 28-sep → 27-nov, 70 tareas, 64 llegaron al PR.
- **Frontend:** 7-oct → 28-nov, 41 tareas, 39 llegaron al PR.
- **Fuente:** `bflow stats --json`, los eventos de cada tarea y los `check.json` guardados, del `.bflow/` de una sola máquina.

**El hallazgo:** el carril light llega al PR en menos de una hora y media en los dos repos y no se ha movido. El carril full del backend pasó de 0.75 h de agente por tarea en la primera quincena de octubre a 4.2 h en la segunda de noviembre (5.5×), con 39% más tokens nuevos (808k → 1.13M). El tiempo se iba sobre todo en el check y en rechazos mecánicos que obligaban al agente a dar otra vuelta.

### Por carril

Medianas por tarea. "Inicio → PR" es tiempo de reloj, con noches y esperas. Las decisiones humanas son aprobaciones y rechazos en gates. Los rechazos del flujo son las veces que bflow devolvió el reporte de un agente.

| Repo · carril | Tareas | Inicio → PR | Agente | Decisiones humanas | Rechazos del flujo (mediana / total) | Tokens nuevos |
|---|---|---|---|---|---|---|
| Backend · full | 37 | 3.3 h | 1.6 h | 7 | 7 / 223 | 945k |
| Backend · light | 12 | 0.9 h | 0.6 h | 3 | 1 / 14 | 305k |
| Backend · hotfix | 15 | 2.3 h | 1.2 h | 4 | 5 / 69 | 356k |
| Frontend · full | 17 | 2.5 h | 1.5 h | 7 | 7 / 159 | 979k |
| Frontend · light | 14 | 0.8 h | 0.5 h | 3 | 0 / 9 | 370k |
| Frontend · hotfix | 8 | 0.5 h | 0.5 h | 2.5 | 3 / 24 | 198k |

### Horas de agente por quincena

Mediana por tarea, según la quincena en que empezó. Entre paréntesis, las tareas del carril full.

| Quincena | Backend full | Backend light | Backend hotfix | Frontend full | Frontend light | Frontend hotfix |
|---|---|---|---|---|---|---|
| sep 2ª | 1.15 (3) | 0.18 | - | - | - | - |
| oct 1ª | 0.75 (11) | 0.77 | 0.45 | 3.70 (1) | 0.32 | 1.44 |
| oct 2ª | 1.57 (9) | 0.45 | 1.50 | 0.74 (3) | 0.56 | 0.23 |
| nov 1ª | 2.09 (7) | 0.25 | 1.91 | 1.30 (10) | 0.54 | 0.58 |
| nov 2ª | 4.16 (7) | 0.81 | 2.49 | 2.32 (3) | 0.49 | 0.73 |

- La subida del full del backend se sostiene dos quincenas seguidas, pero con 7 tareas por quincena.
- La del frontend en noviembre 2ª es de 3 tareas: no es una tendencia.

### Dónde se iba el tiempo

**El check:**
- **Backend:** 7.5 min por corrida (p90 11.4), 225 corridas (134 en verde). Las pruebas con BD (218 s de mediana) y sin BD (162 s) eran ~85% del check. Una tarea full guardaba 5 corridas de mediana: 39.6 min de check.
- **Frontend:** 3.5 min por corrida (p90 5.2), 120 corridas (74 en verde). Pruebas 135 s, build 56 s.
- Parte de los rojos es a propósito: el contrato y la prueba de reproducción del hotfix deben fallar.
- Se excluyen 3 corridas de pruebas del frontend colgadas por falta de timeout; una dejó el check abierto ~50 h.

**El carril full, minutos por fase** (mediana por tarea):

| Fase | Agente BE | Espera humana BE | Agente FE | Espera humana FE |
|---|---|---|---|---|
| discovery | 0.7 | 5.4 | 0.8 | 6.2 |
| spec | 7.1 | 6.6 | 9.2 | 6.6 |
| contract | 18.3 | 1.0 | 17.3 | - |
| implementing | 58.3 | 6.0 | 26.3 | - |
| quality | 2.4 | - | 5.4 | - |
| documenting | 2.5 | - | 1.6 | - |
| walkthrough | - | 7.2 | - | 10.7 |
| in_review | - | 3.7 | - | 3.3 |

- Discovery, spec, revisión y documentación cuestan pocos minutos; el peso está en implementing y contract.
- Además hubo tiempo bloqueado: 20 tareas full del backend sumaron 56.5 h, y 10 del frontend 5.5 h.

**Rechazos del flujo:** 506 en total (311 backend, 195 frontend). Los más frecuentes:

| Código | Backend | Frontend |
|---|---|---|
| `review_incomplete` (el reviewer no abrió todos los archivos) | 52 | 121 |
| `narrative_comment` | 61 | 4 |
| `check_required` | 41 | 11 |
| `repro_test_missing` | 35 | 10 |
| `contract_stale` | 27 | 12 |
| `frozen_changed` | 16 | 4 |
| `contract_green` | 10 | 6 |

**Otra fricción (backend / frontend):**
- Permisos para cambiar pruebas congeladas (`freeze --allow`): 156 / 36.
- Empujones a agentes que terminaron sin reportar: 68 / 50.
- Bloqueos por terminar tres veces sin reportar: 13 / 10.

### Lo que bflow detuvo

| Qué | Backend | Frontend |
|---|---|---|
| Comandos de git destructivos bloqueados | 47 | 17 |
| Acciones que solo puede hacer una persona (aprobar, desbloquear) | 41 | 8 |
| Ediciones de pruebas congeladas bloqueadas | 36 | 9 |
| REJECTED del reviewer independiente | 10 | 8 |
| Walkthrough rechazado por una persona | 16 | 13 |
| Hotfix ligado a una feature ya mergeada | 0 | 1 |

Un bloqueo de prueba congelada es a la vez protección y fricción: evitó cambiar pruebas aprobadas, pero cada caso legítimo pidió un permiso humano.

### Qué cambió en bflow por estas cifras

Ya en `main`, pendientes de versión (ver el [CHANGELOG](../../CHANGELOG.md)):
- `step_timeout` y `timeout` por paso del check.
- `{pkgs_db_affected}` y `{pkgs_nodb_affected}`: solo los paquetes que toca el diff y sus dependientes. En cuatro PRs reales del backend bajaron de 86 a 19-20 los paquetes con BD, salvo el que traía migración, que corrió todo.
- Revisión previa: comentarios narrativos o pruebas congeladas cambiadas cortan el check en segundos.
- `review_incomplete` solo bloquea por archivos 🔴; lo demás queda visible en el walkthrough.
- `bflow check --tests` para el rojo del contrato y del hotfix.
- Además, para trabajar en paralelo: worktrees por tarea con `exclusive` para la BD de pruebas compartida.

Sin cambios: el guard de git destructivo y de `.env`, nada a ramas protegidas, check verde para DONE, el reviewer independiente, las preguntas de producto y el walkthrough.

### Límites

- Los datos son de la máquina de una persona: el `.bflow/` es local y el de los demás no está aquí.
- El tiempo humano es espera en gates, con noches; no es tiempo trabajado.
- Los checks por commit se guardan desde mediados de octubre; antes no hay dato.
- No se midió la calidad después del merge y no hay grupo de control sin bflow.
- Las muestras por quincena son chicas: 7 tareas full por quincena en el backend en noviembre y 3 en la última del frontend.

## Medir el propio repo

- `bflow stats`: una línea por tarea.
- `bflow stats <ID>`: el detalle por fase y por agente.
- `bflow stats --json`: los datos de esta tabla.
- `bflow stats --calls`: el gasto llamada por llamada.

Más en [Medir](guia.md#medir).
