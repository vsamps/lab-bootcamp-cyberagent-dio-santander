# Fundamentos de segurança e análise de vulnerabilidades

Este material reúne conceitos para apoiar avaliações defensivas. Uma análise real depende do ativo, do ambiente, das evidências e das regras de risco da organização.

## Conceitos essenciais

### Ativo

Qualquer elemento que tenha valor e precise de proteção: dados, aplicação, dispositivo, identidade, serviço, processo ou reputação.

### Ameaça

Agente, evento ou circunstância que pode causar dano a um ativo. Pode ser maliciosa ou acidental, interna ou externa. Uma ameaça possível não significa que um incidente ocorreu.

### Fraqueza e vulnerabilidade

Fraqueza é uma condição indesejada de desenho, implementação, configuração ou operação. Vulnerabilidade é uma fraqueza que pode ser explorada em certas condições e produzir impacto. Um alerta automatizado é uma indicação para investigar, não prova isolada de vulnerabilidade.

### Exposição

O quanto um ativo ou ponto de entrada pode ser alcançado, por quem e em quais condições. Um componente exposto à internet pode elevar o risco, mas exposição sozinha não confirma vulnerabilidade.

### Risco

Combinação contextual de probabilidade e impacto. Uma forma simples de organizar a avaliação é usar uma matriz de probabilidade x impacto. Isso ajuda a priorizar, mas não produz uma verdade matemática se as entradas forem apenas qualitativas.

### Probabilidade

Estimativa da chance de um cenário ocorrer dentro de um período e contexto definidos. Considere exposição, pré-requisitos, facilidade de abuso, controles existentes, atividade observada da ameaça e qualidade das evidências. Diga quais fatores sustentam a estimativa e quais são desconhecidos.

### Impacto

Consequências caso o cenário se concretize. Avalie confidencialidade (quem pode ver dados), integridade (quem pode alterar dados ou sistemas) e disponibilidade (quem pode interromper serviços), além de alcance e efeitos para o negócio, pessoas e obrigações legais.

### Severidade e prioridade

Severidade representa a gravidade técnica/contextual do achado. Prioridade de correção também considera exposição, urgência, impacto no negócio, risco residual e custo/viabilidade da correção. Não são automaticamente equivalentes.

### CVE, CWE, CVSS e MITRE ATT&CK

- **CVE (Common Vulnerabilities and Exposures)**: identificador público de uma vulnerabilidade específica divulgada em um produto, biblioteca ou versão conhecida. Em código próprio ou cenário conceitual sem divulgação pública, não existe CVE atribuída.
- **CWE (Common Weakness Enumeration)**: catálogo que classifica o tipo de fraqueza estrutural de software ou arquitetura (ex.: injeção, falha de autenticação), aplicável tanto a código próprio quanto a produtos de terceiros.
- **CVSS (Common Vulnerability Scoring System)**: sistema padronizado para descrever a gravidade técnica por meio de métricas e versões definidas (ex.: v3.1 ou v4.0). Quando não há CVE publicada, pode-se estimar um vetor preliminar para fins educacionais com base nas métricas observáveis, deixando explícito o que é premissa ou dado ausente.
- **MITRE ATT&CK**: base de conhecimento de táticas (o objetivo do adversário, ex.: `TA0001 - Initial Access`) e técnicas/subtécnicas (como o objetivo é alcançado, ex.: `T1190 - Exploit Public-Facing Application`). Na análise defensiva, serve para conectar a falha técnica ao comportamento que precisa ser monitorado, detectado e bloqueado.

Esses referenciais são complementares e têm funções diferentes: a **CWE** aponta a causa estrutural, a **CVE** identifica o caso público específico (quando existir), o **CVSS** mede características técnicas da falha (sem substituir análise de contexto, controles e risco de negócio) e o **MITRE ATT&CK** mapeia o comportamento adversário para apoiar defesa e detecção. Nunca atribua identificadores ou pontuações sem evidência ou fonte verificável.

### Controle e mitigação

Controle é uma medida que reduz probabilidade, impacto ou ambos. Mitigação reduz o risco ou a exposição; pode ser temporária e não corrigir a causa-raiz. Correção definitiva remove ou trata a causa, seguida de validação.

## Boas práticas defensivas

- Aplique menor privilégio: conceda apenas acessos necessários, pelo tempo necessário.
- Use autenticação forte e MFA, especialmente para contas privilegiadas e acesso remoto.
- Mantenha sistemas e dependências atualizados por um processo testado de gestão de patches.
- Armazene segredos em mecanismos apropriados; não os coloque em código, logs, tickets ou repositórios.
- Valide entradas e trate saídas conforme o contexto para reduzir falhas de injeção e exposição de dados.
- Use configurações seguras por padrão e desative serviços, permissões e funcionalidades desnecessários.
- Proteja dados em trânsito e em repouso de acordo com sua sensibilidade; limite coleta, retenção e acesso.
- Registre eventos relevantes com proteção contra alteração e sem gravar segredos ou dados excessivos.
- Mantenha backups protegidos e teste a restauração, não apenas a criação das cópias.
- Use revisão de código, análise de dependências e testes de segurança como parte do ciclo de desenvolvimento.
- Planeje resposta a incidentes e comunique riscos pelos canais adequados.

## Um fluxo básico de avaliação

1. Defina ativo, escopo, responsável e autorização.
2. Colete evidências mínimas e seguras; masque dados sensíveis.
3. Diferencie fatos, inferências e lacunas.
4. Descreva o cenário de risco sem presumir exploração.
5. Avalie impacto e probabilidade com critérios explícitos.
6. Classifique severidade e prioridade; registre confiança e risco residual.
7. Proponha contenção, correção da causa-raiz e prevenção.
8. Valide a correção com revisão ou teste autorizado e não destrutivo.
9. Documente decisões, responsáveis e o que ainda precisa ser acompanhado.

## Princípios de comunicação

- Use linguagem clara e evite alarmismo.
- Não chame um achado de confirmado sem evidência suficiente.
- Não interprete falta de evidência como prova de ausência de risco.
- Declare limites da análise, premissas e confiança.
- Remova ou masque tokens, senhas, chaves, dados pessoais e informações que não sejam necessárias.
- Explique por que a correção reduz o risco e como confirmar que ela funcionou.
