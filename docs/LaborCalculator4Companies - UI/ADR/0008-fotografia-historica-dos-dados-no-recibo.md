# Fotografia histórica dos dados no recibo

**Status:** Accepted  
**Data:** 2026-08-19

## Contexto

O mesmo funcionário pode aparecer em recibos diferentes com cargo, salário e
período de vínculo diferentes. Além disso, alterações posteriores na empresa
ou no cadastro do funcionário não devem modificar silenciosamente um documento
já emitido.

## Decisão

O recibo manterá o `EmployeeID` para preservar seu pertencimento e as regras
de dependência, mas também armazenará uma fotografia de todos os dados exibidos
no cabeçalho no momento do salvamento: identificação da empresa e do
funcionário, cargo, histórico de salários e datas do vínculo.
Também fazem parte da fotografia a cidade e a UF usadas na assinatura do
documento, além da data de emissão escolhida pelo usuário.

## Consequências

- A exportação PDF/DOCX será determinística mesmo após alterações cadastrais.
- O modelo do recibo duplicará dados de apresentação por decisão histórica.
- A criação e a edição do recibo precisarão distinguir campos de identidade
  pré-preenchidos de dados trabalhistas específicos daquela emissão.
