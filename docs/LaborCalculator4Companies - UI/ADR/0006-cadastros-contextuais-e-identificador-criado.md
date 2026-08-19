# Cadastros contextuais e identificador criado

**Status:** Accepted
**Data:** 2026-08-19

## Contexto

Os destinos `company.create` e `employee.create` existiam apenas como
estrutura de navegação. O cadastro de funcionário precisa permanecer ligado a
uma empresa selecionada, e o formulário precisa abrir a tela de detalhes após
a persistência sem deixar um formulário concluído no histórico.

O banco também precisava preservar a unicidade do CNPJ normalizado, enquanto
o modelo atual permite CPF repetido por não representar vínculos trabalhistas.

## Decisão

- O cadastro de empresa pode ser iniciado pelo Acesso rápido ou pela sidebar.
- O cadastro de funcionário só é iniciado pela Tela 1.1 e recebe apenas o
  `CompanyID` pela rota.
- Rotas de detalhes e criação transportam somente identificadores; dados de
  apresentação são consultados pela página na fonte de verdade.
- Os use cases de criação retornam a entidade persistida com seu ID gerado.
- Após o sucesso, a página encerra a sessão de edição, atualiza a lista pai e
  usa `Replace` para abrir os detalhes da entidade criada.
- A existência da empresa é validada antes da criação do funcionário.
- O CNPJ normalizado possui unicidade persistida; conflitos são apresentados
  no campo CNPJ. CPF repetido continua permitido conforme
  [[0005-cpf-repetido-sem-vinculo-trabalhista]].
- CPF e CNPJ são formatados progressivamente na interface e permanecem
  normalizados no domínio e na persistência.

## Consequências

- O contrato dos use cases de criação passa a devolver a entidade criada.
- A Tela 1.1 mantém um handle de reload da lista de funcionários para que o
  retorno do cadastro reflita a nova entidade sem reconstruir a MainPage.
- A guarda de navegação existente também protege formulários de cadastro após
  o primeiro valor preenchido.
- Uma migração incompatível com CNPJs duplicados existentes falha de forma
  explícita; não há mesclagem automática de empresas.
