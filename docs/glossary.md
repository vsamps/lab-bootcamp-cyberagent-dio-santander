# Glossário

# Glossário de segurança

Termos usados pelo CyberAgent, Security Analysis Agent, explicados de forma simples:

## Ativo

Algo que precisa ser protegido, como dados, uma aplicação, uma conta ou um serviço.

## Ameaça

Agente, evento ou circunstância capaz de causar dano. A existência de uma ameaça não prova que houve ataque ou incidente.

## Fraqueza

Defeito ou condição de desenho, código, configuração ou processo que pode contribuir para um problema de segurança.

## Vulnerabilidade

Fraqueza que pode ser explorada em determinadas condições e causar impacto. Um alerta de ferramenta é um indício a validar, não uma confirmação automática.

## Exposição

O grau em que um ativo pode ser alcançado e por quem. Exposição influencia risco, mas não comprova por si só uma vulnerabilidade.

## Probabilidade

Estimativa contextual da chance de um cenário ocorrer. Deve vir acompanhada dos fatores considerados e das incertezas.

## Impacto

Consequência potencial para confidencialidade, integridade, disponibilidade, pessoas ou operação.

## Risco

Combinação de probabilidade e impacto em um contexto definido. Uma matriz ajuda a priorizar, mas depende da qualidade das evidências e dos critérios escolhidos.

## Severidade

Classificação da gravidade de um achado. Não é sinônimo de prioridade de negócio, probabilidade ou pontuação CVSS.

## CVE

Identificador público associado a uma vulnerabilidade divulgada. A existência de uma CVE não significa que todos os sistemas estejam afetados.

## CWE

Catálogo de tipos de fraqueza de software, como categorias de erros de implementação.

## CVSS

Sistema padronizado que descreve características e severidade técnica de vulnerabilidades. Não substitui o contexto, os controles ou a avaliação de risco da organização.

## MITRE ATT&CK

Base de conhecimento aberta que organiza comportamentos adversários em **táticas** (o objetivo técnico, ex.: Acesso Inicial) e **técnicas/subtécnicas** (como a ação ocorre). Usada na defesa para modelagem de ameaças, mapeamento de risco e criação de detecções.

## Mitigação

Medida que reduz exposição ou risco; pode ser temporária e não remover a causa-raiz.

## Correção

Mudança que trata a causa da vulnerabilidade. Deve ser validada de forma autorizada e segura.

## Evidência e hipótese

Evidência é informação observada que sustenta uma conclusão. Hipótese é uma explicação possível que ainda precisa ser testada ou confirmada.

## Falso positivo

Alerta que parece indicar uma falha, mas não se confirma no contexto analisado. Deve ser encerrado com justificativa e evidência, não apenas descartado.

## Harness

O programa ou ambiente em que o agente de IA é executado e recebe instruções e ferramentas. Exemplos incluem Claude Code, Codex e Hermes.

## Skill

Um guia passo a passo que orienta o agente para executar uma tarefa de modo consistente. A skill principal deste projeto é a análise de vulnerabilidades.

## AGENTS.md

Arquivo que descreve a identidade, as instruções e os limites do agente para harnesses compatíveis.