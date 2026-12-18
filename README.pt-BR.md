# ara1956 · Registro de Temperaturas e Segurança Alimentar

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

**Temperaturas de cocção e armazenamento com a zona de perigo impossível de ignorar.**

## O que faz

Registra leituras por tipo (cocção, reaquecimento, quente, frio, congelamento), confere cada uma contra uma regra comum de referência, sinaliza o que estiver na zona de perigo de 5–60 °C e sugere ação corretiva por leitura, com percentual geral de conformidade.

## Demo (determinística, offline)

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

Gráfico gerado pela própria ferramenta (`./bin/ara1956 grafico assets/grafico.svg`):

![grafico](assets/grafico.svg)

## Como rodar

```bash
./bin/ara1956 serve        # http://127.0.0.1:19560
./bin/ara1956 --version
make check
```

Depois abra o endereço impresso (só 127.0.0.1). A interface é trilíngue: inglês por padrão, com seletor PT/ES e preferência salva.

## API local

| Endpoint | Description |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara1956","porta":19560}` |
| `GET /api/demo` | resultado determinístico da demo |
| `POST /api/temperatures` | cálculo principal, corpo JSON como `exemplo/temperatures.json` |

Todos os endpoints são JSON local; nada sai da sua máquina. O servidor escuta só em 127.0.0.1.

## Testes

```bash
make check
```

Os testes cobrem cada regra e limite, a sinalização da zona de perigo, erros de validação, a página trilíngue (dicionários EN/PT/ES, seletor, preferência salva) e os três READMEs linkados.

## Privacidade

Local-first: sem contas, sem telemetria, sem chamadas de rede externas, zero dependências (só biblioteca padrão). Seus dados ficam na sua máquina.

## Limites honestos

Valores apenas de referência — este registro NÃO substitui normas oficiais de segurança alimentar, as regras da autoridade local nem um profissional qualificado. As regras variam por país, alimento e contexto; siga sempre as regras da sua cozinha, calibre o termômetro e descarte em caso de dúvida.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [LICENSE](LICENSE).
