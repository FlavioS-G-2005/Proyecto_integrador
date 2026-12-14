#!/bin/sh
# Pruebas de seguridad y funcionales (bash). Requiere FastAPI (8001) y servidor Go (8080) corriendo.
# Variables: SIGRIC_CLAVE_ADMIN y SIGRIC_CLAVE_USUARIO (las mismas del servicio FastAPI). SIGRIC_URL opcional.
B=${SIGRIC_URL:-http://localhost:8080}
CA=${SIGRIC_CA:+--cacert $SIGRIC_CA}
J='Content-Type: application/json'
code() { curl -s $CA -o /tmp/resp.txt -w "%{http_code}" "$@"; }
mostrar() { printf "%-4s | esperado: %-3s | obtenido: %-3s | %s | %s\n" "$1" "$2" "$3" "$([ "$2" = "$3" ] && echo OK || echo FALLO)" "$(head -c 75 /tmp/resp.txt | tr '\n' ' ')"; }
tok() { sed -n 's/.*"token":"\([^"]*\)".*/\1/p' /tmp/resp.txt; }

echo "== P1 login válido (admin y operador) =="
r=$(code -X POST $B/login -H "$J" -d "{\"usuario\":\"admin\",\"clave\":\"$SIGRIC_CLAVE_ADMIN\"}"); TA=$(tok); printf "P1   | esperado: 200 | obtenido: %s | token recibido (%s caracteres)\n" "$r" "${#TA}"
r=$(code -X POST $B/login -H "$J" -d "{\"usuario\":\"operador\",\"clave\":\"$SIGRIC_CLAVE_USUARIO\"}"); TU=$(tok); printf "P1b  | esperado: 200 | obtenido: %s | token operador (%s caracteres)\n" "$r" "${#TU}"
echo "== P2 clave incorrecta =="; r=$(code -X POST $B/login -H "$J" -d '{"usuario":"admin","clave":"incorrecta123"}'); mostrar P2 401 $r
echo "== P3 usuario inexistente =="; r=$(code -X POST $B/login -H "$J" -d '{"usuario":"fantasma","clave":"incorrecta123"}'); mostrar P3 401 $r
echo "== P4 recurso protegido sin token =="; r=$(code $B/imagenes); mostrar P4 401 $r
echo "== P5 token falso =="; r=$(code -H "Authorization: Bearer 0000" $B/imagenes); mostrar P5 401 $r
echo "== P6 operador lista (permitido) =="; r=$(code -H "Authorization: Bearer $TU" $B/imagenes); mostrar P6 200 $r
echo "== P7 operador intenta crear (denegado por rol) =="; r=$(code -X POST -H "Authorization: Bearer $TU" -H "$J" $B/imagenes -d '{"nombre":"a.jpg","formato":"jpg","peso_mb":1}'); mostrar P7 403 $r
echo "== P8 admin crea imagen (permitido) =="; r=$(code -X POST -H "Authorization: Bearer $TA" -H "$J" $B/imagenes -d '{"nombre":"entrega.jpg","formato":"jpg","peso_mb":2.5}'); mostrar P8 201 $r
ID=$(sed -n 's/.*"id":"\([^"]*\)".*/\1/p' /tmp/resp.txt)
echo "== P9 admin sube .pdf (validación) =="; r=$(code -X POST -H "Authorization: Bearer $TA" -H "$J" $B/imagenes -d '{"nombre":"doc.pdf","formato":"pdf","peso_mb":1}'); mostrar P9 400 $r
echo "== P10 peso negativo =="; r=$(code -X POST -H "Authorization: Bearer $TA" -H "$J" $B/imagenes -d '{"nombre":"x.png","formato":"png","peso_mb":-3}'); mostrar P10 400 $r
echo "== P11 consultar por ID (operador) =="; r=$(code -H "Authorization: Bearer $TU" $B/imagenes/$ID); mostrar P11 200 $r
echo "== P12 operador intenta renombrar (denegado) =="; r=$(code -X PUT -H "Authorization: Bearer $TU" -H "$J" $B/imagenes/$ID -d '{"nombre":"hack.jpg"}'); mostrar P12 403 $r
echo "== P13 admin renombra =="; r=$(code -X PUT -H "Authorization: Bearer $TA" -H "$J" $B/imagenes/$ID -d '{"nombre":"renombrada.jpg"}'); mostrar P13 200 $r
echo "== P14 operador intenta eliminar (denegado) =="; r=$(code -X DELETE -H "Authorization: Bearer $TU" $B/imagenes/$ID); mostrar P14 403 $r
echo "== P15 admin elimina =="; r=$(code -X DELETE -H "Authorization: Bearer $TA" $B/imagenes/$ID); mostrar P15 200 $r
echo "== P16 consultar imagen eliminada (404) =="; r=$(code -H "Authorization: Bearer $TA" $B/imagenes/$ID); mostrar P16 404 $r
echo "== P17 JSON malformado =="; r=$(code -X POST -H "Authorization: Bearer $TA" -H "$J" $B/imagenes -d '{nombre:'); mostrar P17 400 $r
echo "== P18 registro de usuario nuevo y clave débil =="
r=$(code -X POST $B/registro -H "$J" -d '{"usuario":"prueba1","clave":"ClaveSegura-9"}'); mostrar P18 201 $r
r=$(code -X POST $B/registro -H "$J" -d '{"usuario":"prueba2","clave":"corta"}'); mostrar P18b 400 $r
echo "== P19 fuerza bruta: 6 intentos fallidos sobre 'operador' =="
for i in 1 2 3 4 5 6; do r=$(code -X POST $B/login -H "$J" -d "{\"usuario\":\"operador\",\"clave\":\"mala$i\"}"); printf "intento %s -> %s\n" $i $r; done
echo "== P20 tras el bloqueo, ni la clave correcta entra =="; r=$(code -X POST $B/login -H "$J" -d "{\"usuario\":\"operador\",\"clave\":\"$SIGRIC_CLAVE_USUARIO\"}"); mostrar P20 429 $r
