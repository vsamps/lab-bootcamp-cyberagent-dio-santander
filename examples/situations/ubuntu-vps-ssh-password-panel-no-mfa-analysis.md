# Análise de Cenário — VPS Ubuntu 26.04.1 LTS Exposta com SSH por Senha (`root` ativo) e Painel sem MFA

**Data:** 2026-12-19  
**Tipo:** Análise de postura de segurança e configuração em servidor exposto à internet  
**Ativo / SO:** VPS privada com Ubuntu 26.04.1 LTS (atualizado)  
**Ambiente:** Produção (sistema de vendas)  
**Controles existentes:** Apenas padrões do SO; HTTPS no painel do provedor VPS (sem MFA)

---

## Visão geral do cenário analisado

O cenário envolve uma VPS de produção suportando um sistema de vendas, atualizada com **Ubuntu 26.04.1 LTS**, sem recursos adicionais de segurança ativos além dos padrões. Os dois pontos de entrada administrativos relatados são:

1. **SSH na porta `22`**, exposto à internet, aceitando autenticação por **senha** tanto para usuários comuns quanto para **`root`**.
2. **Painel de administração do próprio provedor da VPS**, acessível via **HTTPS**, porém **sem MFA** (autenticação em dois fatores).

> **Conceito importante:** há diferença entre uma **vulnerabilidade de software (CVE)** — um defeito em um programa/versão específica — e uma **fraqueza de configuração/exposição** (deixar acessos privilegiados expostos com proteção mínima). Mesmo atualizado, um servidor recém-instalado não vem endurecido (*hardening*) por padrão para exposição direta à internet.

---

## 1. Resumo e conclusão

- **Achados principais (confirmados pela configuração relatada):**
  1. **SSH exposto à internet na porta `22` com senha e login direto como `root`**, sem controles compensatórios além do padrão.
  2. **Painel do provedor da VPS sem MFA**, protegido apenas por senha mesmo com HTTPS.
- **Status:** Fraquezas de configuração **confirmadas** pelo relato; **comprometimento não demonstrado** (não há evidência de incidente/invasão fornecida).
- **Confiança da avaliação:** **Média-alta** — a arquitetura de acesso está clara, restando confirmar detalhes como força das senhas, existência de firewall no provedor, logs de autenticação e exposição de outras portas da aplicação de vendas.
- **Risco contextual provisório:** **Alto** | **Prioridade:** **Alta**

---

## 2. Contexto e escopo

- **Ativo:** VPS privada rodando **Ubuntu 26.04.1 LTS**, com sistema operacional e pacotes atualizados.
- **Ambiente:** **Produção**, suportando um **sistema de vendas**.
- **Exposição e fronteiras de confiança:** acesso direto pela internet via SSH (porta `22`) e via painel web do provedor (com HTTPS). O painel do provedor é especialmente sensível porque atua *fora* do Ubuntu (pode reiniciar, destruir, restaurar backups ou abrir console de emergência da VPS).
- **Escopo autorizado:** análise estática/conceitual da configuração informada (sem testes ativos no servidor).
- **Limitações:** não foram analisados código, portas e regras da aplicação de vendas, nem logs do sistema ou firewall de borda do provedor.

---

## 3. Evidências e descrição do achado

- **Observado diretamente (relatado):**
  - Ubuntu 26.04.1 LTS atualizado.
  - Nenhum recurso adicional de segurança ativo além dos padrões.
  - SSH acessível pela internet na porta `22`, aceitando senha para `root` e usuários comuns.
  - Painel do provedor da VPS usando HTTPS, mas **sem MFA**.
- **Inferências / hipóteses (a confirmar):**
  - Sem firewall restritivo ou bloqueio automático (ex.: `fail2ban`), o SSH na porta `22` tende a receber varreduras e tentativas automatizadas contínuas vindas da internet.
  - O sistema de vendas possivelmente processa dados cadastrais, pedidos ou informações comerciais/pessoais (o que precisa ser confirmado para avaliar impacto regulatório).
- **Dados ainda necessários para descartar risco residual/incidente:** revisão de logs de autenticação (tentativas/acessos bem-sucedidos inesperados), força/unicidade das senhas atuais, existência de firewall no provedor e lista de portas expostas pela aplicação.

---

## 4. Classificação técnica (CWE, CVE, CVSS e MITRE ATT&CK)

- **CWE (fraquezas estruturais):**
  - [`CWE-308` — Use of Single-factor Authentication](https://cwe.mitre.org/data/definitions/308.html): tanto o SSH (por senha) quanto o painel do provedor (sem MFA) dependem de um único fator ("algo que você sabe").
  - [`CWE-307` — Improper Restriction of Excessive Authentication Attempts](https://cwe.mitre.org/data/definitions/307.html): ausência de limitação/bloqueio adicional contra tentativas repetidas de autenticação no SSH (*condicional*: confirmar se há proteção no provedor ou `fail2ban`).
  - [`CWE-250` — Execution with Unnecessary Privileges](https://cwe.mitre.org/data/definitions/250.html): permitir login remoto direto como `root` viola o princípio do menor privilégio.
- **CVE:** **Não aplicável (cenário de configuração/exposição, sem CVE pública específica identificada).** O sistema está atualizado; o problema aqui não é um bug no código do OpenSSH/Ubuntu, mas **como o acesso está configurado**. *(É justamente por isso que usamos **CWE** em vez de CVE neste tipo de achado.)*
- **CVSS (v3.1) — vetor preliminar educacional** *(não é nota oficial nem substitui o risco de negócio)*:
  - Vetor observável parcial: `AV:N / AC:? / PR:N / UI:N / S:? / C:H / I:H / A:H`
  - **Métricas observáveis:**
    - `AV:N` (*Network*): SSH e painel alcançáveis pela internet.
    - `PR:N` (*Privileges Required: None*): um agente externo não precisa de acesso prévio para tentar autenticar.
    - `UI:N` (*User Interaction: None*): não exige ação de um usuário para tentar acesso direto.
    - `C:H / I:H / A:H`: comprometimento de `root` ou do painel do provedor dá controle total sobre confidencialidade, integridade e disponibilidade da VPS.
  - **Métricas que impedem fechar uma pontuação numérica exata:**
    - `AC` (*Attack Complexity*): depende da força/reaproveitamento das senhas e da existência de bloqueio de tentativas (não confirmados).
    - `S` (*Scope*): no SSH isolado tende a `U` (*Unchanged*), mas no **painel do provedor** pode ser `C` (*Changed*) caso a mesma conta controle outros servidores, DNS, backups ou faturamento.
  - *Nota técnica:* o CVSS foi criado para vulnerabilidades técnicas de software; para ausências de controle como "sem MFA" ou "`root` via senha", ele serve apenas como exercício de leitura de métricas — não como nota fechada.
- **MITRE ATT&CK** *(foco defensivo e de detecção)*:
  - **Tática:** [`TA0006` — Credential Access](https://attack.mitre.org/tactics/TA0006/) | **Técnica:** [`T1110.001` — Brute Force: Password Guessing](https://attack.mitre.org/techniques/T1110/001/)
    - *Relação defensiva:* descreve tentativas repetidas de adivinhar senhas contra o SSH ou o painel. Logs de falha de autenticação no SSH (`journalctl -u ssh` / `/var/log/auth.log`) e registros de login do provedor ajudam a detectar esse padrão.
  - **Tática:** [`TA0001` — Initial Access](https://attack.mitre.org/tactics/TA0001/) | **Técnicas:** [`T1078.003` — Valid Accounts: Local Accounts](https://attack.mitre.org/techniques/T1078/003/) e [`T1078.004` — Valid Accounts: Cloud Accounts](https://attack.mitre.org/techniques/T1078/004/)
    - *Relação defensiva:* se uma senha for adivinhada, vazada ou reaproveitada, o acesso ocorre como login "legítimo" (conta local/`root` no Ubuntu ou conta do painel VPS). Monitorar logins bem-sucedidos de origens/horários incomuns é essencial para detecção.

---

## 5. Cenário de risco

Em nível defensivo, há **dois caminhos independentes** para controle total da VPS:

1. **Via SSH (`T1110.001` → `T1078.003`):** o serviço responde na porta padrão `22` para qualquer origem na internet, aceitando senha inclusive para o usuário mais previsível e privilegiado (`root`). Senhas fracas, reutilizadas ou expostas em outros vazamentos viabilizam acesso administrativo direto.
2. **Via painel do provedor (`T1078.004`):** embora o **HTTPS** proteja o tráfego em trânsito contra escuta na rede, ele **não protege contra credencial comprometida** (phishing, vazamento ou reuso de senha). Sem MFA, quem obtiver usuário e senha do painel controla a VM por fora do sistema operacional — inclusive podendo contornar ajustes feitos dentro do Ubuntu.

---

## 6. Impacto

Como se trata de **produção de um sistema de vendas**, os impactos plausíveis são severos:

- **Confidencialidade — Alta (plausível):** acesso a banco de dados, histórico de vendas, credenciais/chaves de API de pagamento e eventuais dados pessoais de clientes.
- **Integridade — Alta (plausível):** alteração de pedidos, preços, código da aplicação, criação de contas ocultas ou adulteração de backups armazenados na mesma VPS.
- **Disponibilidade — Alta (plausível):** interrupção do sistema de vendas, paralisação de faturamento ou até exclusão/reinstalação da VPS via painel do provedor.
- **Alcance e negócio:** perda direta de receita e reputação comercial. Caso o sistema trate dados pessoais de clientes (nome, e-mail, CPF, endereço etc.), um acesso indevido pode configurar incidente de segurança sob a **LGPD**, exigindo avaliação e possível notificação à ANPD e aos titulares.

*(Os impactos acima são **plausíveis** em caso de comprometimento; não há evidência de que tenham ocorrido.)*

---

## 7. Probabilidade

- **Estimativa qualitativa (contextual, não estatística):** **Média a Alta** no médio prazo caso não haja correção.
- **Fatores que sustentam a estimativa:**
  - Exposição direta à internet (porta `22` é alvo constante de automação);
  - Ausência de MFA no painel e uso de senha no SSH (fator único);
  - Login direto de `root` habilitado (o atacante não precisa descobrir um nome de usuário válido);
  - Ausência de camadas extras de detecção/bloqueio confirmadas.
- **Fator que reduz parcialmente / incerteza:** se as senhas forem muito longas, aleatórias e exclusivas, a probabilidade de adivinhação cai — mas o risco de vazamento/phishing continua elevado sem MFA e chaves SSH.

---

## 8. Severidade, risco e prioridade

- **Método utilizado (provisório):** matriz qualitativa simples **Probabilidade × Impacto** (Baixo / Médio / Alto / Crítico):
  - **Impacto:** **Alto** (produção de sistema de vendas, controle total possível);
  - **Probabilidade:** **Média-Alta** (exposição pública + fator único + `root` ativo + sem bloqueios adicionais);
  - **Risco contextual:** **Alto**.
- **Separação importante:**
  - **Severidade técnica:** **Alta** (permite comprometimento administrativo completo com fator único exposto);
  - **Risco contextual:** **Alto** (amplificado pelo ambiente de produção de vendas e pelo controle do painel do provedor);
  - **Prioridade de correção:** **Alta / Imediata** — medidas de baixo custo e alto impacto defensivo, executadas com cuidado para não interromper o acesso administrativo em produção.

---

## 9. Correção recomendada

Como se trata de **produção**, faça um **snapshot/backup** antes de alterar configurações, execute em **janela de mudança** e **mantenha uma segunda sessão SSH aberta** ao editar o `sshd_config` para não ficar trancado para fora.

### 1) Contenção imediata (baixo esforço, maior redução de risco)

- **Ativar MFA no painel do provedor VPS** e usar senha longa e exclusiva (gerenciador de senhas). Reduz drasticamente o risco de tomada de conta (`T1078.004`).
- **Restringir a porta `22` no firewall** (do provedor e/ou `ufw` no Ubuntu) apenas aos IPs administrativos fixos — ou, melhor ainda, acessar SSH por **VPN** (ex.: WireGuard). Se os IPs forem dinâmicos, planeje a restrição para não perder acesso.
- **Ativar firewall (`ufw`)** com política padrão de negar entrada (`default deny incoming`), liberando apenas o estritamente necessário (ex.: `80/443` da aplicação de vendas e o SSH restrito).

### 2) Correção definitiva da causa-raiz

- **Criar usuário administrativo comum com `sudo`** (sem compartilhar contas entre pessoas).
- **Migrar o SSH para autenticação por chave pública** (ex.: `ed25519` protegida com *passphrase*) e, **somente depois de testar o login com chave em nova sessão**, desabilitar:
  - `PermitRootLogin no`
  - `PasswordAuthentication no`
- **Atenção ao Ubuntu 26.04.1 LTS:** o arquivo `/etc/ssh/sshd_config` inclui sobrescritas em `/etc/ssh/sshd_config.d/*.conf` — confira esses arquivos também, pois a imagem do provedor pode conter uma regra habilitando senha ali.
- Validar a sintaxe com `sudo sshd -t` antes de recarregar o serviço (`ssh.socket` / `ssh`).

### 3) Prevenção de recorrência e detecção (ligada ao MITRE ATT&CK)

- Instalar e configurar **`fail2ban`** (ou equivalente no provedor) para bloquear origens com múltiplas falhas de login (`CWE-307` / `T1110.001`).
- Manter atualizações automáticas de segurança (`unattended-upgrades`) e **backups testados** (restauração periódica fora da própria VPS).
- Monitorar alertas/logs de login bem-sucedido e falho no SSH e no painel do provedor (`T1078.003` / `T1078.004`), preferencialmente enviando cópia para um local externo.
- *Observação:* mudar a porta `22` para outra porta apenas reduz ruído de bots comuns (*segurança por obscuridade*); **não substitui** chave SSH, firewall e `PermitRootLogin no`.

---

## 10. Validação e risco residual

- **Validação segura (autorizada e não destrutiva):**
  - **Painel VPS:** testar logout e novo login confirmando a exigência do segundo fator (MFA).
  - **SSH:** em uma nova janela/sessão (mantendo a antiga aberta), confirmar que:
    1. o login como `root` é recusado;
    2. o login por senha é recusado para usuários comuns;
    3. o login por chave SSH no usuário comum + elevação via `sudo` funciona normalmente;
    4. `sudo sshd -T` exibe `permitrootlogin no` e `passwordauthentication no`.
  - **Firewall:** confirmar com `sudo ufw status verbose` (e no painel do provedor) que apenas as portas realmente necessárias do sistema de vendas e do acesso administrativo estão liberadas.
- **Risco residual:** mesmo com SSH e painel endurecidos, não existe risco zero. Permanecem como frentes a revisar a **aplicação de vendas em si** (código, banco de dados, HTTPS, autenticação dos clientes, cabeçalhos, backups), a gestão de chaves SSH dos administradores e a resposta a incidentes.

---

## 11. Orientação de mentor e próximo passo

- **Principal lição técnica:** manter o sistema operacional atualizado é necessário, mas **não protege contra má configuração de acesso**. Não há CVE no Ubuntu neste cenário, mas há CWEs claras de autenticação e privilégio que habilitam técnicas do MITRE ATT&CK usadas diariamente por bots e atacantes em servidores expostos.
- **Próximo passo sugerido:** revisar de forma segura a configuração efetiva atual do SSH (`/etc/ssh/sshd_config` e `/etc/ssh/sshd_config.d/*.conf`) e os logs básicos de acesso para verificar se já houve tentativas ou logins inesperados antes de aplicar o *hardening* — mascarando IPs, nomes de usuário e qualquer dado sensível antes de compartilhar trechos.

---

## Referências oficiais consultadas

- MITRE CWE — [`CWE-308` (Use of Single-factor Authentication)](https://cwe.mitre.org/data/definitions/308.html), [`CWE-307` (Improper Restriction of Excessive Authentication Attempts)](https://cwe.mitre.org/data/definitions/307.html), [`CWE-250` (Execution with Unnecessary Privileges)](https://cwe.mitre.org/data/definitions/250.html).
- MITRE ATT&CK — Táticas [`TA0001` (Initial Access)](https://attack.mitre.org/tactics/TA0001/) e [`TA0006` (Credential Access)](https://attack.mitre.org/tactics/TA0006/); Técnicas [`T1110.001` (Password Guessing)](https://attack.mitre.org/techniques/T1110/001/), [`T1078.003` (Local Accounts)](https://attack.mitre.org/techniques/T1078/003/) e [`T1078.004` (Cloud Accounts)](https://attack.mitre.org/techniques/T1078/004/).
- Ubuntu / OpenSSH Documentation — gerenciamento via `ssh.socket` e inclusão de arquivos drop-in em `/etc/ssh/sshd_config.d/*.conf` no Ubuntu 26.04 LTS.
