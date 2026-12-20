# Análise de Cenário — Backdoor com Process Injection em `explorer.exe` e Persistência (Windows 11 Pro)

**Data:** 2026-12-19  
**Tipo:** Cenário simulado de pós-exploração e detecção defensiva  
**Ativo / SO:** Estação Windows 11 Pro  
**Telemetria disponível:** Logs nativos do sistema operacional (sem Sysmon, EDR ou SIEM)

---

## Visão geral conceitual do fluxo relatado

No cenário simulado, a cadeia de pós-exploração tem três objetivos defensivamente bem distintos:

1. **Exploit inicial + `shellcode` de backdoor:** o exploit explora uma falha para executar um `shellcode` (um pequeno bloco de código de máquina, geralmente carregado direto na memória para evitar deixar arquivos óbvios no disco) que sobe um `backdoor` (canal de controle remoto não autorizado).
2. **Migração (`process injection`) para o `explorer.exe`:** um `PID` (*Process ID*) é o número que identifica um processo em execução. Ao migrar para o `explorer.exe` (o processo da interface gráfica do Windows, que costuma rodar o tempo todo enquanto o usuário está logado), o código tenta evitar que a conexão morra se o processo original do exploit fechar — e ainda se mistura a um processo legítimo do sistema.
3. **Persistência pós-reboot:** como o que está apenas em memória desaparece ao reiniciar a máquina, o mecanismo de persistência cria um gatilho no disco ou no sistema (algo executado de novo no boot ou no logon) para reestabelecer o backdoor.

---

## 1. Resumo e conclusão

- **Achado:** Estação Windows 11 Pro com indícios de pós-exploração (arquivos `.exe` desconhecidos em pastas temporárias) em um cenário de backdoor com `process injection` em `explorer.exe` e persistência pós-reboot, **sem telemetria ativa** além dos logs nativos do SO.
- **Status:** **Possível / parcialmente confirmado** (a existência dos `.exe` desconhecidos é uma evidência concreta do relato; a ligação deles com o backdoor, a persistência e o exploit inicial ainda precisa ser correlacionada).
- **Confiança da avaliação:** **Média** para o mapeamento comportamental e recomendações de detecção; **baixa** para a causa-raiz (exploit inicial desconhecido) e para a severidade técnica exata.
- **Risco contextual provisório:** **Alto** | **Prioridade:** **Alta** (tanto para contenção em cenário real quanto para estruturar visibilidade antes de investigar mais).

---

## 2. Contexto e escopo

- **Ativo:** Estação com **Windows 11 Pro**.
- **Ambiente:** Cenário simulado/estudo (caso seja uma máquina real conectada à rede, trate como incidente ativo antes de qualquer teste).
- **Controles e telemetria observados:** Apenas logs nativos do Windows (sem Sysmon, EDR ou SIEM).
- **Limitações/dados ausentes:** Exploit inicial, nível de privilégio (usuário comum vs administrador/`SYSTEM`), protocolo de comunicação do backdoor, conteúdo/assinatura dos `.exe` encontrados e mecanismo exato de persistência.

---

## 3. Evidências e descrição do achado

- **Observado diretamente no relato:** Windows 11 Pro; ausência de telemetria ativa; arquivos `.exe` desconhecidos em pastas temporárias (como `%TEMP%` ou `C:\Windows\Temp`).
- **Relatado como hipótese/cenário:** Entrada via exploit desconhecido, execução de `shellcode` de backdoor, migração para o `PID` do `explorer.exe` e persistência pós-reboot.
- **Ponto de atenção (falso positivo vs evidência real):** Pastas temporárias frequentemente recebem instaladores legítimos. Um `.exe` desconhecido ali é um **indício forte para triagem**, não prova isolada de que ele é o backdoor ou o responsável pelo exploit inicial — é preciso checar origem, *hash*, assinatura digital e vínculo com execução/persistência.
- **Dados ainda necessários para confirmar:** Data/hora de criação (*timestamp*) dos `.exe`, *hash*/assinatura digital, processo pai, mecanismo de persistência associado e conexões de rede de saída.

---

## 4. Classificação técnica (CWE, CVE, CVSS e MITRE ATT&CK)

- **CWE:** **Não determinada** — a CWE identifica a *fraqueza estrutural* que permitiu a invasão (por exemplo, falha de memória, erro de validação ou configuração insegura). Como o exploit inicial é desconhecido, não há base para atribuir um ID sem suposição.
- **CVE:** **Não aplicável / Não determinada no momento** — a CVE identifica uma falha pública em um produto/versão específica. Sem saber qual serviço ou aplicativo foi explorado inicialmente, não há CVE vinculável. *(Diferença rápida: CWE = tipo de erro; CVE = caso específico divulgado em um software real.)*
- **CVSS (v3.1 / v4.0):** **Não determinado (sem pontuação fechada)** — métricas essenciais do vetor de entrada (`AV` origem do ataque, `AC` complexidade, `PR` privilégios e `UI` interação do usuário) dependem do exploit inicial. Como premissa educacional **apenas de impacto pós-comprometimento**, um backdoor ativo em estação Windows tende a gerar impacto potencial elevado em `C` (Confidencialidade), `I` (Integridade) e `A` (Disponibilidade) dependendo do privilégio obtido.
- **MITRE ATT&CK** *(foco defensivo e de detecção)*:
  - **Acesso inicial / Execução (hipótese do vetor desconhecido):** `TA0001` — *Initial Access* (ex.: `T1190` — *Exploit Public-Facing Application*, *se* veio de serviço exposto) ou `T1203` — *Exploitation for Client Execution* (*se* veio de navegador, leitor de PDF ou documento). *Pendente de confirmação.*
  - **Entrega de arquivos/estágio:** `T1105` — *Ingress Tool Transfer* (tática [`TA0011`](https://attack.mitre.org/tactics/TA0011/) — *Command and Control*), aplicável se os `.exe` ou o payload foram baixados de servidor externo após o acesso inicial.
  - **Injeção de processo:** `T1055` — *Process Injection* (táticas `TA0004` — *Privilege Escalation* e `TA0005` — *Defense Evasion*), usada ao migrar para o `explorer.exe` para ocultar a execução e evitar perder a sessão se o processo inicial morrer. *(A subtécnica exata depende de evidência de memória/APIs.)*
  - **Persistência (candidatas mais comuns no Windows):** `TA0003` — *Persistence*, principalmente `T1547.001` (*Registry Run Keys / Startup Folder*), [`T1053.005`](https://attack.mitre.org/techniques/T1053/005/) (*Scheduled Task*) ou [`T1543.003`](https://attack.mitre.org/techniques/T1543/003/) (*Windows Service*).
  - **Comunicação remota:** [`TA0011`](https://attack.mitre.org/tactics/TA0011/) — *Command and Control* (técnica específica pendente de análise de protocolo/rede).

---

## 5. Cenário de risco

No cenário descrito, o risco central é a **combinação de camuflagem + persistência + ponto cego de monitoramento**:

1. Sem saber o exploit inicial, o mesmo caminho de entrada pode continuar aberto (mesmo se os `.exe` de `Temp` forem apagados).
2. Ao migrar para o `explorer.exe` (`T1055`), o código passa a rodar dentro de um processo legítimo que existe o tempo todo na sessão do usuário, dificultando a detecção visual no Gerenciador de Tarefas.
3. Os `.exe` desconhecidos em pastas temporárias são um padrão típico de *dropper* (arquivo auxiliar que baixa/dispara o payload) ou de alvo da persistência.
4. **Ponto cego crítico:** logs nativos padrão do Windows não enxergam bem injeção em memória (`process injection`) e costumam ter auditoria avançada de linha de comando, registro e tarefas agendadas desabilitada por padrão.

---

## 6. Impacto

- **Confidencialidade (plausível: Alto):** no contexto do `explorer.exe`, o backdoor consegue acessar ao menos os arquivos, documentos e sessões do usuário logado; se houver privilégio elevado, pode alcançar toda a máquina.
- **Integridade (plausível: Alto):** possibilidade de alterar configurações, instalar novos binários e manter persistência.
- **Disponibilidade (plausível: Médio a Alto):** risco de degradação, encerramento de serviços ou implantação de payloads destrutivos.
- **Alcance e negócio:** em laboratório isolado, o efeito se limita ao ambiente de estudo; em rede corporativa, há risco de movimentação lateral e possível exposição de dados pessoais (impacto regulatório/LGPD) dependendo do que a estação acessa.
- **Separando fatos:** o impacto **demonstrado** até agora são apenas arquivos desconhecidos em pasta temporária; os demais são **plausíveis** pelo cenário descrito.

---

## 7. Probabilidade

- **Avaliação contextual provisória (não estatística):** **Alta** para a continuidade/reexecução do malware *se* a persistência estiver ativa e não houver telemetria/contenção.
- **Para o exploit inicial:** **Não determinada**, pois não são conhecidas a exposição, a superfície de ataque nem as versões exatas de aplicativos/serviços vulneráveis.

---

## 8. Severidade, risco e prioridade

- **Método:** Matriz qualitativa provisória *(Impacto × Probabilidade)* com base nas evidências parciais.
- **Severidade técnica:** Não fechada (depende do exploit/CVE/CVSS).
- **Risco contextual provisório:** **Alto** (impacto plausível alto × probabilidade alta de permanência sem detecção ativa).
- **Prioridade:** **Alta** — priorize isolar/preservar evidências (se for máquina viva) e habilitar visibilidade para enxergar o que está faltando.

---

## 9. Correção recomendada e passos para regular a detecção

### 1) Contenção imediata e preservação (se a máquina estiver em execução)

- **Isole da rede antes de reiniciar:** reiniciar apaga o `shellcode` que estiver apenas na memória (perdendo evidência) e pode disparar a persistência no boot.
- **Não apague os `.exe` antes da triagem:** registre caminho completo, tamanho, data/hora de criação e modificação (*timestamp*), *hash* e assinatura digital. Isso vira a âncora da linha do tempo.

### 2) Como detectar e investigar o exploit inicial com os logs nativos atuais

Como não há telemetria ativa, trabalhe em **linha do tempo** (use o horário de criação dos `.exe` em `Temp` e investigue os minutos anteriores):

1. **Verifique o que vem ativo por padrão no Windows:**
   - **Log `System` — Event ID `7045`:** registra instalação de novo serviço ou driver (*habilitado por padrão*). Útil para checar persistência via `T1543.003`.
   - **Log `Microsoft-Windows-Windows Defender/Operational` — Event IDs `1116` e `1117`:** mostram detecções (`1116`) e ações de remediação/quarentena (`1117`) feitas pelo Defender.
   - **Log `Microsoft-Windows-TaskScheduler/Operational` — Event IDs `106` e `200`:** registram criação/registro de tarefa agendada (`106`) e execução de ação (`200`), ajudando a identificar `T1053.005` *(confira se esse canal está habilitado)*.
   - **Log `Microsoft-Windows-PowerShell/Operational` — Event ID `4104`:** *Script Block Logging*, que registra blocos de código PowerShell executados — essencial se o payload foi baixado ou acionado por script.
2. **Cheque os logs de segurança que podem estar desabilitados por padrão:**
   - **`Security` — `4688`** (criação de processo; exige configuração extra para incluir a *CommandLine* completa), **`4698`** (tarefa agendada criada), **`4697`** (serviço instalado) e **`4657`** (valor de Registro modificado — útil para `T1547.001`).
   - *Atenção:* se esses eventos não aparecerem, **não conclua que nada aconteceu** — eles costumam vir desligados no Windows 11 Pro.
3. **Revisão manual (somente leitura) dos pontos de persistência mais comuns:**
   - Chaves `Run` e `RunOnce` em `HKCU` e `HKLM` (`Software\Microsoft\Windows\CurrentVersion\...`);
   - Pastas `Startup` do usuário e de todos os usuários;
   - Tarefas Agendadas e Serviços apontando para pastas temporárias (`%TEMP%`, `AppData`, `C:\Windows\Temp`).
4. **Dica prática para achar o exploit inicial:** correlacione o horário de criação do `.exe` em `Temp` com histórico/logs de aplicações voltadas ao usuário (navegador, downloads, leitor de PDF/Office) ou serviços de rede/autenticação. Se os logs estiverem desligados, a causa inicial pode não ser recuperável apenas pelo Event Viewer.

### 3) Como regular a detecção daqui para frente (correção de visibilidade e prevenção)

1. **Habilite a auditoria nativa essencial** (via Política de Auditoria Avançada do Windows / GPO local):
   - Criação de processo (`4688`) **com linha de comando**;
   - Criação de tarefas agendadas (`4698`) e serviços (`4697`);
   - Auditoria de Registro (`4657`) focada nas chaves de persistência (`Run`/`RunOnce`);
   - *Script Block Logging* do PowerShell (`4104`).
2. **Feche o ponto cego de `process injection` com o Sysmon (Microsoft Sysinternals):**
   - Logs nativos do Windows não enxergam bem `T1055`. Com o Sysmon configurado, passa-se a capturar:
     - **Event ID `8` (`CreateRemoteThread`):** sinal clássico de injeção de thread em outro processo (ex.: um processo inesperado criando thread em `explorer.exe`);
     - **Event ID `10` (`ProcessAccess`):** abertura de handle/acesso à memória de outro processo;
     - **Event ID `13` (`RegistryEvent` — Value Set):** gravação de valores em chaves de persistência no Registro.
3. **Correção definitiva e endurecimento (*hardening*):**
   - Aplique atualizações do Windows 11 Pro e dos aplicativos instalados (ajuda a fechar o exploit inicial mesmo antes de identificá-lo);
   - Use **menor privilégio** (conta padrão no uso diário, não administrador);
   - Avalie controle de aplicações (*allowlisting*, como WDAC ou AppLocker) para restringir a execução de `.exe` desconhecidos dentro de pastas graváveis pelo usuário como `%TEMP%`;
   - Em incidente real confirmado com injeção + backdoor, **reconstruir a estação a partir de imagem limpa** costuma ser mais seguro do que apenas apagar os arquivos.

---

## 10. Validação e risco residual

- **Como validar a detecção com segurança:** em ambiente controlado/autorizado, confirme se os eventos configurados (`4688` com linha de comando, `4104`, `106`, `4657` e, se adotado, Sysmon `8`, `10`, `13`) estão realmente sendo gravados no Visualizador de Eventos e ajuste filtros de ruído (processos legítimos também disparam alguns desses IDs) para manter alertas acionáveis.
- **Risco residual:** em uma máquina sem envio de logs para um servidor central/SIEM, um atacante com privilégio administrativo/`SYSTEM` pode tentar desligar ou limpar logs locais. Além disso, nenhuma combinação de controles garante risco zero — especialmente enquanto o vetor inicial não for esclarecido.

---

## 11. Orientação de mentor e próximo passo

- **Principal lição técnica:** achar `.exe` em pasta temporária é só a ponta do fio, não o fim da investigação. Como o Windows 11 Pro padrão tem baixa telemetria para injeção em memória (`T1055`), regular a detecção começa por ancorar a linha do tempo nos metadados do arquivo, checar os logs nativos disponíveis (`7045`, `1116`/`1117`, `106`/`200`, `4104`) e ativar auditoria avançada + Sysmon para enxergar o que antes ficava invisível.
- **Próximo passo sugerido:** verificar nos logs nativos se existe algum evento próximo à data/hora de criação desses `.exe` em `Temp` (como `7045`, `1116`/`1117` ou alguma entrada de inicialização apontando para eles) — mascarando usuário, host ou IP real antes de compartilhar qualquer trecho.

---

## Referências oficiais consultadas

- MITRE ATT&CK — Tática [`TA0011` (Command and Control)](https://attack.mitre.org/tactics/TA0011/), Técnicas [`T1053.005` (Scheduled Task)](https://attack.mitre.org/techniques/T1053/005/), [`T1543.003` (Windows Service)](https://attack.mitre.org/techniques/T1543/003/), além de `T1055`, `T1547.001`, `T1105`, `T1190` e `T1203` em `attack.mitre.org`.
- Microsoft Learn — Documentação oficial de *Windows Security Auditing* (Event IDs `4688`, `4698`, `4697`, `7045`, `4657`, `1116`/`1117`, `4104`, `106`/`200`) e *Sysmon* (Event IDs `8`, `10`, `13`).
