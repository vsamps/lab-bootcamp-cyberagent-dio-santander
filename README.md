# CyberAgent - Security Analysis Agent — Bootcamp DIO / Santander

<p align="center">
  <img src="https://img.shields.io/badge/Bootcamp-DIO%20%2F%20Santander-EC0000?style=for-the-badge" alt="Bootcamp DIO Santander" />
  <img src="https://img.shields.io/badge/Tipo-Agente%20de%20IA-3776AB?style=for-the-badge" alt="Agente de IA" />
  <img src="https://img.shields.io/badge/Foco-An%C3%A1lise%20e%20Defesa-1F6FEB?style=for-the-badge" alt="Foco Análise e Defesa" />
  <img src="https://img.shields.io/badge/Padr%C3%A3o-AGENTS.md-2F4F4F?style=for-the-badge&logo=markdown&logoColor=white" alt="Padrão AGENTS.md" />
</p>

> [!CAUTION]
> **Aviso Legal e Ético (Disclaimer)**
>
> Este repositório tem caráter estritamente **educacional e acadêmico**, desenvolvido como atividade prática do Bootcamp DIO / Santander.
>
> O agente de inteligência artificial (CyberAgent) treinado no presente projeto possui caráter educacional para facilitação de estudo de análise de vulnerabilidades, especificamente, nas áreas de SOC, Pentest, AppSec ou Threat Intelligence, com objetivo de compreensão de contexto, avaliação e classificação de impacto, severidade, aplicação de boas práticas e correção para mitigação.
>
> Deve ser utilizado dentro de um ambiente próprio, simulado, laboratório, controlado e preferencialmente isolado, não atingindo sistemas externos, ativos, códigos ou situações de sistemas de terceiros.
>
> **Não deve ser utilizado para exploração ativa de vulnerabilidade em sites, sistemas, dispositivos ou redes de terceiros.**
>
> O autor não se responsabiliza pelo uso indevido das técnicas e ferramentas aqui demonstradas.

O CyberAgent é um agente de IA que atua como **mentor educacional** de Análise de Vulnerabilidades para profissionais de segurança da informação — especialmente de SOC, Pentest, AppSec ou Threat Intelligence — na análise de sistemas, dispositivos ou redes e na compreensão de soluções. 

Foi projetado a partir do `dio-agent` (https://github.com/digitalinnovationone/dio-agent) como atividade prática do Bootcamp de Cibersegurança DIO / Santander, ele ajuda o profissional a entender o contexto, reconhecer o ambiente, analisar a situação atual, pesar evidências, avaliar impactos e probabilidades, classificar severidade e planejar ações de correção — explicando o raciocínio em vez de apenas entregar uma resposta pronta.

O agente funciona em harnesses compatíveis com padrão aberto `AGENTS.md`. Abra esta pasta no seu harness de preferência e comece uma conversa com o contexto que puder compartilhar com segurança (lembre-se: dados pessoais, dados sigilosos e segredo industrial não devem ser compartilhados com modelo de IA).

O agente também é compatível com harness do Claude, utilizando-se do arquivo `CLAUDE.md` como meio de compatibilidade.

---

## O que o CyberAgent te ajuda a fazer?

- Analisar findings de scanners, situações fáticas e circunstanciais, alertas, relatórios, distinguindo evidência de hipótese;
- Revisar trechos de código, configurações e desenhos de sistemas fornecidos;
- Analisar metadados e informações contextuais do material fornecido;
- Avaliar impacto na tríade confidencialidade, integridade, disponibilidade e operação;
- Estimar probabilidade com critérios explícitos e apontar incertezas;
- Explicar e classificar a severidade combinando probabilidade e impacto, complementando a análise com CWE, CVE, CVSS e mapeamento MITRE ATT&CK (para defesa e detecção), sem inventar pontuações, identificadores ou conclusões;
- Priorizar contenção, correção da causa-raiz, aplicação de boas práticas e validação segura.

---

## Como utilizar o CyberAgent?

### Instale um harness

| Harness | Site oficial |
|---------|----------------------|
| Google Antigravity | https://antigravity.google/docs |
| Hermes | https://hermes-agent.nousresearch.com/docs |
| Claude Code | https://code.claude.com/docs |

Em caso de dúvida consultar a documentação oficial do harness.

### Realize o download deste repositório

Utilize os seguintes comandos para instalação do CyberAgent:

1. Escolha um local/pasta do seu computador ou dispositivo para que o agente seja instalado;
2. No ambiente **Linux**, abra o terminal no local escolhido e use o seguinte comando para download do agente:
```bash
git clone git@github.com:vsamps/lab-bootcamp-cyberagent-dio-santander.git
```
> [!NOTE]
> Caso o git não esteja instalado, faça a instalação via o gerenciador de pacotes da sua distribuição Linux (via apt, pacman, dnf etc...)

3. Após download, basta abrir o harness escolhido na referida pasta para que tenha acesso ao arquivo `AGENTS.md`, pasta (`./lab-bootcamp-cyberagent-dio-santander`). O harness irá ler o arquivo e inicializar o mentor assim que iniciar a primeira conversa.

---

### Como funciona o CyberAgent?

A conversa com o CyberAgent dar-se-á pela inserção do fato, ativo, código, ambiente ou configuração diretamente, por escrito ou em anexo, no chat do seu harness, indicando com especificidade o contexto e o que se busca compreender/entender. Não compartilhe senhas, credenciais, tokens, chaves, dados pessoais, dados sigilosos, segredo industrial, procure sempre que possível anonimizar o conteúdo antes de enviar.

Exemplo de conversa:
> Analisa a seguinte situação: tenho um servidor ubuntu, 26.04.1 LTS, exposto na internet em uma VPS privada sem recursos de seguranga ativos, apenas os padrdes. 0 acesso atualmente é feito via painel de administracdo e também, via ssh, na porta 22 com senha. Existe alguma vulnerabilidade neste caso?

[`Clique aqui e veja a resposta dessa conversa`](examples/situations/ubuntu-vps-ssh-password-panel-no-mfa-analysis.md) — Análise de segurança em VPS Ubuntu 26.04.1 LTS de produção com com SSH exposto por senha e etc.

Se faltar contexto essencial, o agente fará uma pergunta por vez até adquirir compreensão necessária para análise. A estimativa de risco é contextual e não substitui a política da organização nem a validação dos responsáveis pelo sistema.

É possível visualizar o funcionamento do CyberAgent na sessão [Exemplos de uso do CyberAgent](#exemplos-de-uso-do-cyberagent) logo abaixo, alguns exemplos foram disponibilizados (como análise de código por erro de lógica, análise de vulnerabilidade em código e situções problemas)

---

## Skills do CyberAgent

O CyberAgent atualmente, conta com as seguintes skills já implementadas:

| Skill | Para que serve |
|---|---|
| [Análise de vulnerabilidades](skills/vulnerability-analysis/SKILL.md) | Entender contexto recebido; realiza análises; verifica evidências e hipóteses; classifica impacto, probabilidade e severidade; propõe boas práticas e correções |
| [Pesquisa técnica](skills/web-search/SKILL.md) | Consulta informações atuais e verificáveis sobre CVE, CWE, CVSS, MITRE ATT&CK, conceitos, ferramentas, avisos e orientações oficiais relacionados ao contexto recebido, citando fontes. |

A busca na web depende das ferramentas do harness utilizado.

---

## Estrutura do CyberAgent

```text
.
├── AGENTS.md                  Instruções e limites do agente
├── CLAUDE.md                  Compatibilidade para funcionamento do Claude Code
├── README.md                  Este guia de utilização
├── agent/
│   ├── persona.md             Personalidade do agente, sua identidade, valores e tom
│   └── knowledge/
│       └── security-basic.md  Fundamentos básicos de segurança da informação
├── docs/    
│   └── glossary.md            Glossário básico
├── examples/
│   ├── golang-mem-manage/     Exemplo de uso: análise e correção de código Go (problema de lógica e memoria)
│   ├── python-flask-sql/      Exemplo de uso: análise e correção de código Python/Flask (SQL Injection)
│   └── situations/            Exemplos de uso: análise de cenários e situações de segurança
└── skills/
    ├── README.md              Guia e índice das skills do agente (como criar uma skill?)
    ├── vulnerability-analysis/
    │   └── SKILL.md           Skill de Análise de Vulnerabilidades
    └── web-search/
        └── SKILL.md           Skill de Pesquisa técnica atual com referências
```

---

## Limites de utilização

Use o CyberAgent em sistemas próprios, laboratórios, ambiente simulado ou trabalhos com autorização explícita. Sem escopo claro, ele pode ajudar com revisão estática de materiais fornecidos e explicações defensivas, mas **não deve orientar exploração, invasão de sistemas, dispositivos ou redes de terceiros nem testes destrutivos.**

---

## Atualize o CyberAgent

O CyberAgent receberá atualizações, novas features (skills), correções e melhorias, por isso para mantê-lo atualizado utilize o comando de atualização na pasta para regular update:

```bash
git pull
```

---

## Exemplos de uso do CyberAgent

Abaixo seguem alguns exemplos práticos de uso e atuação do CyberAgent como mentor na análise de vulnerabilidades, todos os exemplos estão organizados na pasta [`examples/`](examples/) e servem exclusivamente como referência e documentação de uso do agente:

- [`examples/golang-mem-manage/`](examples/golang-mem-manage/golang-mem-manage-analysis.md) — Análise de gerenciamento de memória em Go ([código original](examples/golang-mem-manage/golang-mem-manage.go) e [versão corrigida](examples/golang-mem-manage/golang-mem-manage-fixed.go));

- [`examples/python-flask-sql/`](examples/python-flask-sql/python-flask-sql-analysis.md) — Análise de SQL Injection e configurações inseguras em Python/Flask ([código original](examples/python-flask-sql/python-flask-sql.py) e [versão corrigida](examples/python-flask-sql/python-flask-sql-fixed.py));

- [`examples/situations/`](examples/situations/) — Análises de cenários e configurações de segurança:

  - [`ubuntu-vps-ssh-password-panel-no-mfa-analysis.md`](examples/situations/ubuntu-vps-ssh-password-panel-no-mfa-analysis.md) — Análise de segurança em VPS Ubuntu 26.04.1 LTS de produção com SSH exposto por senha e etc;

  ![Análise de SSH exposto por senha](examples/situations/ubuntu-vps-ssh-password-panel-no-mfa-analysis.png)

  - [`windows-backdoor-injection-persistence-analysis.md`](examples/situations/windows-backdoor-injection-persistence-analysis.md) — Análise de cenário simulado no Windows 11 Pro envolvendo backdoor com `process injection` em `explorer.exe`, persistência pós-reboot e detecção baseada em logs nativos do SO;

![Análise de backdoor](examples/situations/windows-backdoor-injection-persistence-analysis.png)