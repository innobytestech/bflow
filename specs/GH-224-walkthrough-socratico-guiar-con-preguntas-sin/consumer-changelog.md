# Cambios para quien consume bflow: GH-224

## Rompe compatibilidad

No. Comandos, flags, configuración, campos y forma de la salida JSON quedan igual. Solo cambia el texto de una pregunta.

## Cambio de comportamiento

- **Pregunta del gate `walkthrough`.** `bflow next` en el gate `walkthrough` devuelve otro texto en `question`.
  - Antes: `Recorre el diff con el review-map. ¿Apruebas el PR?`
  - Ahora: `Recorre el diff contestando lo que esperas de cada cambio. ¿Apruebas el PR?`
  - Las opciones (`Aprobar y abrir PR`, `No me convence (volver a implementar)`) no cambian.
- **Skill `walkthrough` instalada.** La sesión del leader guía con preguntas antes de mostrar cada hunk. Hace falta correr `bflow install` para que la skill instalada tome el cambio; si no lo corres, la skill vieja sigue activa.

## Qué tiene que hacer el consumidor

Nada en el cliente. Si muestras `question` tal cual, ya muestra el texto nuevo. Si lo comparas contra un texto fijo, actualiza la comparación.
