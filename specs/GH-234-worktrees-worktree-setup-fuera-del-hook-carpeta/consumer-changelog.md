# Cambios para consumidores: GH-234

## Cambio de comportamiento

### `guard --post` ya no corre `vcs.worktree_setup` al recrear el worktree

- **Antes:** si el hook recreaba el worktree de la tarea (porque lo borraste a mano), corría `vcs.worktree_setup` dentro del hook.
- **Después:** el hook no corre `vcs.worktree_setup`. Recrea el worktree, copia lo de `vcs.worktree_copy` y avisa en el mismo mensaje la carpeta y el comando a correr:

```text
vcs.worktree_setup no corrió en el hook; córrelo a mano en <carpeta>: <comando>
```

- **Qué tienes que hacer:** si tu proyecto configura `vcs.worktree_setup` y el aviso aparece, ejecuta el comando indicado dentro de la carpeta del worktree. Si no lo configuras, no cambia nada.
- Lo que ya no pasa: que el hook corte el setup a mitad por su tope de tiempo.

### Recreación de la rama de la tarea

- **Antes:** si la rama de la tarea no existía en local ni en el remoto, bflow creaba la carpeta padre del worktree y después fallaba.
- **Después:** falla antes de crear nada; no queda una carpeta vacía.
- Una rama que existe solo en el remoto se recrea con seguimiento (`origin/<rama>`).
- **Qué tienes que hacer:** si la recreación falla con `la rama "<rama>" no existe ni local ni en origin`, recrea o publica la rama de la tarea y vuelve a correr el comando.

## Sin cambios en formas, campos, enums ni códigos de error

Los comandos y la salida JSON conservan su forma. El único texto nuevo es el aviso de arriba.
