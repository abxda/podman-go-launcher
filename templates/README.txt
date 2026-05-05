Coloca aquí los archivos .zip de plantillas que el launcher debe ofrecer
en el wizard "Crear proyecto".

Nombres esperados (case-sensitive):
  - desestacionalizador.zip          (Ejercicio 1 del taller)
  - taller_rag_plantilla.zip         (Ejercicio 2 del taller)

Cada zip debe contener, en su raíz, los archivos del proyecto incluyendo:
  - .devcontainer/devcontainer.json
  - los fuentes del ejercicio
  - cualquier requirements.txt / pyproject / etc. necesario

Para añadir una plantilla nueva:
  1. Pon su zip en esta carpeta.
  2. Edita projects/projects.go y añade una entrada al `catalog` con su id,
     título, descripción y nombre de zip.
  3. Recompila con build.bat / build.sh.
