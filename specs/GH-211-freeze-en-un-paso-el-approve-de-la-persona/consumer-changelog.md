# Changelog para consumidores: GH-211 freeze en un paso

Afecta a quien integra con bflow por JSON, por el adapter de la sesión principal o por los comandos de la terminal.

## Rompe compatibilidad

### 1. La opción de la gate `decision` que pide `freeze --allow` cambia de `command`

Antes, la opción traía `command` = `bflow approve <ID> --gate decision --choice n` y los archivos iban en `description` como texto para correr a mano.

Ahora, si la opción lista pruebas congeladas:

```json
{
  "id": "opt1",
  "label": "…",
  "command": "bflow freeze GH-211 --allow internal/x/x_test.go --allow internal/y/y_test.go --choice 1",
  "human": true,
  "description": "Lo corre una persona en su terminal, o en el chat con `! bflow freeze GH-211 …`: libera las pruebas, aprueba esta opción y relanza al implementer."
}
```

Qué tiene que hacer el consumidor:

- No ejecutar `command` si `human` es `true`. Mostrarlo a la persona, con la sugerencia `! <command>` en el chat o que lo corra en su terminal, y después seguir con `bflow status <ID>`.
- Las opciones sin pruebas congeladas no cambian: siguen con `approve` y sin `human`.

### 2. La gate `freeze_allow` ya no ofrece "Ya lo corrí"

Antes, sus opciones eran `done` (`bflow status <ID>`) y `block`.

Ahora, las opciones son:

- `freeze`: `label` "Liberar las pruebas (lo corre una persona)", `command` = `bflow freeze <ID> --allow <f1> [--allow <f2>…]`, `human: true`.
- `block`: sin cambios.

La pregunta trae el comando exacto con todos los archivos pendientes. Si un cliente buscaba la opción `done`, debe buscar `freeze`.

### 3. Adapter de la sesión principal sin actualizar

Una sesión con el adapter anterior intenta correr la opción `human`. El guard la bloquea con un mensaje que explica qué hacer. Para evitarlo, correr `bflow render` (y `bflow install`) antes de usar la versión nueva.

## Cambios compatibles

### `bflow freeze --allow` aprueba la decisión y devuelve el `next`

Con una gate `decision` pendiente y la opción elegida con pruebas congeladas, el comando:

- libera todas las pruebas que listaba esa opción en un solo paso;
- aprueba la gate `decision` con esa opción (`approve --gate decision --choice n`);
- devuelve el `next`, que será el spawn del implementer si no queda ninguna prueba pendiente.

Uso nuevo:

- `--allow <archivo>` ahora es repetible.
- `--choice <n>` es opcional. Sin él, bflow usa la única opción que lista todos los archivos pedidos.

Sin gate `decision` pendiente, `--allow` solo da el permiso y devuelve el `next` vigente, como antes.

Respuesta de éxito: el código sigue siendo `freeze_allowed`; ahora trae `data.files` (lista de archivos liberados) y el `next`.

### Errores nuevos del comando `bflow freeze`

| Código | Cuándo | Qué pasa |
|---|---|---|
| `not_frozen` | un archivo pedido no es una prueba congelada de la tarea | rechazo sin cambios en `frozen-tests.json` ni en la gate |
| `allow_not_in_option` | el archivo no está en la opción (`--choice` o ninguna opción lo lista) | rechazo sin cambios |
| `allow_ambiguous` | más de una opción lista esos archivos y falta `--choice` | rechazo sin cambios; reintentar con `--choice n` |
| `usage` | `--choice` sin una gate `decision` pendiente | rechazo sin cambios |

Los cuatro son códigos de rechazo; no cambian ningún archivo.

### Campo nuevo en las opciones JSON

`options[].human` (booleano, solo aparece cuando es `true`). Un cliente que no lo conozca puede ignorarlo, pero si lo ignora y corre `command`, la sesión ejecuta un comando que el guard bloquea.

### Permisos

Sin cambios. `bflow freeze` sigue negado a todo agente y a la sesión principal. `approve` no libera pruebas. El permiso se gasta solo con un DONE aceptado del implementer.
