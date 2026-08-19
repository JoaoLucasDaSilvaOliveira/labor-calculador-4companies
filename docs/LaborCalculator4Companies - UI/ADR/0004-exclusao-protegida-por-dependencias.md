# Bloqueio de exclusão quando existem dependências

A aplicação bloqueará a exclusão de uma empresa que possua funcionários e de
um funcionário que possua recibos. A interface sempre pedirá confirmação para
excluir, mas não removerá dependências automaticamente: o usuário deverá
excluir primeiro os recibos, depois o funcionário e, por fim, a empresa. Essa
ordem reduz o risco de perda ampla e mantém explícita a regra de negócio. A
verificação será feita contra o estado persistido no momento da ação, e uma
exclusão permitida exibirá uma confirmação de sucesso antes de retornar ao
contexto pai.
