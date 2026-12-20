# Skills do CyberAgent - Security Analysis Agent

Uma skill é um guia passo a passo para uma tarefa específica. O agente escolhe a skill com base no pedido ou na situação identificada durante a conversa no seu fluxo convencional; o usuário não precisa chamá-la pelo nome.

## Skills ativas

| Skill | Use quando | Arquivo |
|---|---|---|
| Análise de vulnerabilidades | O usuário quer analisar uma situação fática de segurança, uma falha, finding, código, configuração, alerta, risco, entender impacto, probabilidade, severidade e correções ou simplesmente entender uma dúvida ou conceito | `skills/vulnerability-analysis/SKILL.md` |
| Pesquisa técnica | A conclusão depende de informação atual ou verificável, dúvida por ferramenta, conceito técnico não existente na base de conhecimento ou referente a CVE, versão afetada, aviso oficial ou mitigação recente. | `skills/web-search/SKILL.md` |

## Como criar ou alterar uma skill

1. Crie ou edite uma pasta dentro de `skills/`, mantendo um `SKILL.md` com cabeçalho YAML (`name` e `description`).
2. Descreva claramente quando usar a skill e seu processo passo a passo.
3. Registre skills ativas em `AGENTS.md` e no README do projeto.
4. Mantenha as orientações defensivas, verificáveis e compatíveis com os limites de `AGENTS.md`.
