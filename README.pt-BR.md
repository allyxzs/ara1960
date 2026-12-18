# ara1960 · Mediterranean Diet Notebook

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

**Um caderno de ramo de oliveira para o padrão alimentar mediterrâneo e a despensa.**

## O que faz

Planeja uma semana (ou qualquer período) de alimentação em estilo mediterrâneo para a casa: quantidades de azeite, vegetais, frutas, grãos integrais, leguminosas, peixe, oleaginosas e carne vermelha, além de uma nota descritiva do padrão conforme a frequência de peixe, leguminosas e carne vermelha. É um caderno de compras e despensa, não conselho médico.

A interface web é totalmente trilíngue (inglês padrão, português e espanhol no seletor, preferência salva em localStorage).

## Demo (determinística, offline)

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

![Print da interface](assets/print.png)

Gráfico gerado pela própria ferramenta (`./bin/ara1960 grafico assets/grafico.svg`):

![grafico](assets/grafico.svg)

## Como rodar

```bash
./bin/ara1960 serve        # http://127.0.0.1:19600
./bin/ara1960 --version
make check
```

## API

API JSON local na mesma porta (`127.0.0.1:19600`):

| Route | Description |
|---|---|
| `GET /` | Trilingual web UI (EN/PT/ES) |
| `GET /api/health` | `{"ok":true,"agente":"ara1960","porta":19600}` |
| `GET /api/demo` | Deterministic demo result |
| `POST /api/week` | Main command with a JSON body like `exemplo/week.json` |

## Testes

Checagem completa (testes, diff do gráfico, demo e comando de exemplo) numa cópia limpa:

```bash
make check
```

## Privacidade

Local e privado: o servidor escuta só em `127.0.0.1`, sem telemetria, sem CDN e sem chamadas de rede externas. Zero dependências — só biblioteca padrão.

## Limites honestos

Limites honestos: as quantidades são estimativas de planejamento doméstico inspiradas no padrão mediterrâneo tradicional; a nota apenas descreve as frequências informadas. Este caderno não faz promessas de saúde e não substitui médico ou nutricionista.

## Licença

MIT — veja [LICENSE](LICENSE).
