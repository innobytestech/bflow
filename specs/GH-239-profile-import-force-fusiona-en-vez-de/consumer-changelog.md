# Consumer Changelog: GH-239

## Resumen

**Rompe compatibilidad (comportamiento):** `bflow profile import <archivo> --force` ahora reemplaza el perfil completo. Antes fusionaba los valores del archivo con los del perfil existente, así que una clave que el archivo no traía se conservaba. Si tu script dependía de esa fusión, tiene que incluir en el archivo todas las claves que quiere conservar.

## Qué cambia

**Antes:** con `--force` el perfil existente se fusionaba con el archivo. Una clave local como `tracker.project` que el archivo no traía seguía en el perfil.

**Ahora:** con `--force` el perfil queda exactamente igual al contenido del archivo. Las claves que el archivo no trae se borran del perfil.

Sin cambios en:
- Sin `--force`, un perfil existente con otros valores sigue fallando con `profile_exists`, y no se escribe nada.
- Importar un perfil que no existe sigue creándolo, con o sin `--force`.
- Los otros perfiles no se tocan.

## Ejemplo

Perfil `acme` existente:

```yaml
tracker:
  adapter: plane
  url: https://plane.local
  workspace: otro
  project: VIEJO
```

Archivo `acme.yaml` importado con `--force`:

```yaml
tracker:
  adapter: plane
  url: https://plane.acme.dev
  workspace: otro
```

**Antes:** `tracker.project` queda en `VIEJO`.
**Ahora:** `tracker.project` desaparece del perfil; el perfil queda igual a `acme.yaml`.

Comando sin cambios:

```
bflow profile import acme.yaml --name acme --force
```

Salida JSON sin cambios en su forma: `code` es `profile_saved` cuando termina bien.

## Qué tiene que hacer el consumidor

- Si importas perfiles con `--force` y necesitas una clave que el archivo no trae (por ejemplo `tracker.project` puesto a mano), inclúyela en el archivo antes de importar, o vuelve a configurarla después de importar.
- Si no usas `--force`, no hay nada que cambiar.

## Errores

Sin errores nuevos. Los códigos `profile_exists`, `invalid` y `profile` siguen igual.
