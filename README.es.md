# ara1960 · Mediterranean Diet Notebook

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

**Un cuaderno de rama de olivo para el patrón alimentario mediterráneo y la despensa.**

## Qué hace

Planifica una semana (o cualquier período) de alimentación de estilo mediterráneo para el hogar: cantidades de aceite de oliva, verduras, fruta, cereales integrales, legumbres, pescado, frutos secos y carne roja, además de una nota descriptiva del patrón según la frecuencia de pescado, legumbres y carne roja. Es un cuaderno de compras y despensa, no consejo médico.

La interfaz web es totalmente trilingüe (inglés por defecto, portugués y español en el selector, preferencia guardada en localStorage).

## Demo (determinista, sin conexión)

```bash
./bin/ara1960 demo
./bin/ara1960 week exemplo/week.json
```

```json
{
  "people": 4,
  "days": 7,
  "olive_oil_ml": 840,
  "vegetables_kg": 11.2,
  "fruit_kg": 5.6,
  "whole_grains_g": 4200,
  "legumes_dry_g": 960,
  "fish_g": 1120,
  "red_meat_g": 480,
  "nuts_g": 840,
  "pattern_score": 100,
  "warnings": [
    "pattern_note"
  ]
}
```

![Captura de la interfaz](assets/print.png)

Gráfico generado por la propia herramienta (`./bin/ara1960 grafico assets/grafico.svg`):

![grafico](assets/grafico.svg)

## Cómo ejecutarlo

```bash
./bin/ara1960 serve        # http://127.0.0.1:19600
./bin/ara1960 --version
make check
```

## API

API JSON local en el mismo puerto (`127.0.0.1:19600`):

| Route | Description |
|---|---|
| `GET /` | Trilingual web UI (EN/PT/ES) |
| `GET /api/health` | `{"ok":true,"agente":"ara1960","porta":19600}` |
| `GET /api/demo` | Deterministic demo result |
| `POST /api/week` | Main command with a JSON body like `exemplo/week.json` |

## Pruebas

Comprobación completa (pruebas, diff del gráfico, demo y comando de ejemplo) en una copia limpia:

```bash
make check
```

## Privacidad

Local y privado: el servidor escucha solo en `127.0.0.1`, sin telemetría, sin CDN y sin llamadas de red externas. Cero dependencias — solo biblioteca estándar.

## Límites honestos

Límites honestos: las cantidades son estimaciones de planificación doméstica inspiradas en el patrón mediterráneo tradicional; la nota solo describe las frecuencias indicadas. Este cuaderno no hace promesas de salud y no sustituye a un médico o dietista.

## Licencia

MIT — ver [LICENSE](LICENSE).
