# ara1956 · Registro de Temperaturas y Seguridad Alimentaria

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

**Temperaturas de cocción y almacenamiento con la zona de peligro imposible de ignorar.**

## Qué hace

Registra lecturas por tipo (cocción, recalentado, caliente, frío, congelación), revisa cada una contra una regla común de referencia, marca lo que esté en la zona de peligro de 5–60 °C y sugiere una acción correctiva por lectura, con porcentaje general de conformidad.

## Demo (determinista, sin conexión)

```bash
./bin/ara1956 demo
./bin/ara1956 temperatures exemplo/temperatures.json
```

```json
{
  "total": 8,
  "compliant": 5,
  "compliance_pct": 62.5,
  "danger_count": 2,
  "readings": [
    {
      "item": "Chicken breast",
      "kind": "cook",
      "temp_c": 76,
      "rule": ">= 74 C",
      "status": "pass",
      "action": "log and serve"
    },
    {
      "item": "Ground beef",
      "kind": "cook",
      "temp_c": 68,
      "rule": ">= 74 C",
      "status": "fail",
      "action": "keep cooking until the rule is met, then re-measure"
    },
    {
      "item": "Cold salad",
      "kind": "cold-hold",
      "temp_c": 3.5,
      "rule": "<= 5 C",
      "status": "pass",
      "action": "log and keep chilled"
    },
    {
      "item": "Soup bain-marie",
      "kind": "hot-hold",
      "temp_c": 57,
      "rule": ">= 60 C",
      "status": "danger",
      "action": "reheat rapidly to >= 74 C or discard per your local rules"
    },
    {
      "item": "Milk jug",
      "kind": "cold-hold",
      "temp_c": 8,
      "rule": "<= 5 C",
      "status": "danger",
      "action": "chill rapidly, check time in the danger zone, discard if unsure"
    },
    {
      "item": "Reheated stew",
      "kind": "reheat",
      "temp_c": 78,
      "rule": ">= 74 C",
      "status": "pass",
      "action": "log and serve"
    },
    {
      "item": "Ice cream",
      "kind": "freeze",
      "temp_c": -20,
      "rule": "<= -18 C",
      "status": "pass",
      "action": "log and keep frozen"
    },
    {
      "item": "Steamed rice",
      "kind": "hot-hold",
      "temp_c": 65,
      "rule": ">= 60 C",
      "status": "pass",
      "action": "log and keep hot"
    }
  ]
}
```

![Screenshot](assets/print.png)

Gráfico generado por la propia herramienta (`./bin/ara1956 grafico assets/grafico.svg`):

![grafico](assets/grafico.svg)

## Cómo ejecutarlo

```bash
./bin/ara1956 serve        # http://127.0.0.1:19560
./bin/ara1956 --version
make check
```

Luego abre la dirección impresa (solo 127.0.0.1). La interfaz es trilingüe: inglés por defecto, con selector PT/ES y preferencia guardada.

## API local

| Endpoint | Description |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara1956","porta":19560}` |
| `GET /api/demo` | resultado determinista de la demo |
| `POST /api/temperatures` | cálculo principal, cuerpo JSON como `exemplo/temperatures.json` |

Todos los endpoints son JSON local; nada sale de tu máquina. El servidor escucha solo en 127.0.0.1.

## Pruebas

```bash
make check
```

Las pruebas cubren cada regla y límite, la marca de zona de peligro, errores de validación, la página trilingüe (diccionarios EN/PT/ES, selector, preferencia guardada) y los tres README enlazados.

## Privacidad

Local-first: sin cuentas, sin telemetría, sin llamadas de red externas, cero dependencias (solo biblioteca estándar). Tus datos quedan en tu máquina.

## Límites honestos

Valores solo de referencia — este registro NO sustituye las normas oficiales de seguridad alimentaria, las reglas de la autoridad local ni a un profesional cualificado. Las reglas varían por país, alimento y contexto; sigue siempre las reglas de tu cocina, calibra el termómetro y descarta ante la duda.

## Licencia

MIT — Copyright (c) 2026 allyxzs. Ver [LICENSE](LICENSE).
