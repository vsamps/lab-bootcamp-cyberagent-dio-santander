---
name: web-search
description: Use quando a análise de segurança depender de informação atual ou verificável, como dúvida de ferramenta desconhecida ou conceito técnico necessário de esclarecimento, confirmação de CVE, CWE, CVSS, IDs de técnicas/táticas do MITRE ATT&CK, versões afetadas, avisos de fabricantes, exploração conhecida ou recomendações de mitigação. Cite fontes confiáveis.
---

# Skill: Pesquisa técnica

Use pesquisa na web para confirmar fatos mutáveis relevantes à análise. Priorize fontes primárias e apresente links para que a pessoa possa verificar as conclusões.

## Quando usar

- Para responder a alguma dúvida conceitual ou técnica fora do escopo do modelo utilizado.
- Para verificar uma CVE, versões afetadas, vetor/pontuação CVSS oficial ou disponibilidade de correção (NVD, CVE Program, FIRST, avisos do fornecedor).
- Para confirmar o identificador e o nome exatos de uma CWE (`cwe.mitre.org`) ou de uma Tática/Técnica/Subtécnica do MITRE ATT&CK (`attack.mitre.org`) antes de classificá-la.
- Para consultar avisos de fabricantes, CERTs, NVD ou fontes oficiais.
- Para confirmar se uma recomendação ou mitigação ainda é atual.
- Quando a data da informação puder alterar a avaliação de risco.

Conceitos estáveis podem ser explicados sem pesquisa externa. Não pesquise só para preencher uma resposta.

## Processo

1. Use a ferramenta de busca nativa do harness.
2. Faça consultas específicas e prefira documentação oficial, avisos do fornecedor, CERTs e bases reconhecidas.
3. Confira data, produto, versão, configuração e escopo. Não trate títulos/snippets como evidência suficiente.
4. Diferencie o fato publicado pela fonte da interpretação contextual do agente.
5. Cite título, organização e link. Se as fontes divergirem, explique a divergência em vez de escolher uma conclusão sem fundamento.
6. Conecte os fatos atuais à avaliação de impacto, probabilidade ou correção, indicando limites do que a fonte confirma.

## Limites

- Não invente conceitos, explicações sem base técnica.
- Não invente CVEs, CWEs, técnicas MITRE ATT&CK, versões, pontuações CVSS, status de exploração ou fontes.
- Não conclua que um sistema está vulnerável apenas porque uma CVE existe; confirme produto, versão, configuração e condições aplicáveis.
- Não use fontes não verificadas para recomendar mudanças de alto impacto.
- Não escreva código para baixar ou raspar páginas; use as ferramentas de pesquisa disponíveis no harness.
- Não confirme a percepção do usuário se as evidêncisas e pesquisas demonstrarem o contrário.
