import type { Text, Topic } from './types'

const CRUD_END = 'Toque no "?" ao lado de cada parte para saber mais.'

/** Passo a passo de cada tela, aberto por "Como usar esta tela". */
export const SCREENS = {
  budget: {
    title: 'Como responder o orçamento',
    lines: [
      'Confira o nome da oficina, o número do orçamento, o veículo e a validade.',
      'Leia os itens e os preços. Desmarque o que não quer fazer agora.',
      'Se quiser, escreva um recado.',
      'Toque em "Aprovar tudo" (ou "Aprovar itens marcados") ou em "Recusar orçamento" e depois em "Confirmar".',
      'Pronto: a tela mostra a resposta registrada. Para mudar algo, fale com a oficina.',
      'Se aparecer que venceu, mudou ou foi encerrado, fale com a oficina para receber outro.',
    ],
  },
  login: {
    title: 'Como entrar',
    lines: [
      'Digite seu e-mail e sua senha e toque em "Entrar".',
      'Se você é cliente e quer responder um orçamento, não precisa de senha: abra o link que a oficina enviou.',
      'Não lembra a senha? Peça ao dono da oficina (funcionário) ou ao suporte (dono).',
    ],
  },
  notFound: {
    title: 'Página não encontrada',
    lines: [
      'O endereço digitado não existe ou está incompleto.',
      'Cliente com link de orçamento: abra o link inteiro que a oficina enviou, ou peça outro.',
      'Quem usa o sistema: toque em "Voltar ao dashboard".',
    ],
  },
  dashboard: {
    title: 'Como usar o dashboard',
    lines: [
      'Comece por "Precisa de atenção": toque no cartão para abrir a lista e resolver.',
      'Toque nos cartões para abrir a tela correspondente. Alguns gráficos também levam a listas.',
      'Use "Personalizar" para escolher o que aparece e em que ordem.',
    ],
  },
  orders: {
    title: 'Como achar e abrir uma OS',
    lines: [
      'Para um atendimento novo, toque em "Nova OS".',
      'Para achar uma existente, use os filtros.',
      'Toque no número da OS para abrir.',
    ],
  },
  orderNew: {
    title: 'Como criar uma OS',
    lines: [
      'Escolha o cliente e, se houver, o veículo. Se faltar, cadastre antes.',
      'Escolha "Serviço" ou "Orçamento" e anote quilometragem e observações.',
      'Busque e adicione as peças e serviços; ajuste quantidades e preços.',
      'Confira o total e toque em "Salvar OS". A ficha abre com os próximos passos.',
    ],
  },
  orderEdit: {
    title: 'Como editar uma OS',
    lines: [
      'Mude o que for preciso nos dados e nos itens.',
      'Itens já lançados mantêm o preço, a menos que você o altere.',
      'O total não pode ficar menor que o já pago: devolva a diferença antes.',
      'Toque em "Salvar OS".',
    ],
  },
  order: {
    title: 'Como conduzir uma OS',
    lines: [
      {
        text: 'Na chegada do veículo, preencha a "Vistoria de entrada" e tire as fotos.',
        feature: 'inspection',
      },
      'Se for orçamento, apresente ao cliente ("Imprimir" ajuda) e registre a resposta dele.',
      'Aprovado, toque em "Iniciar serviço". Use "Aguardar peça" se precisar parar.',
      'Terminou? "Finalizar serviço" e avise o cliente.',
      'Na retirada, "Entregar veículo": receba o saldo e confirme.',
      'Desistência: "Cancelar OS" e, se houve sinal, "Devolver".',
    ],
  },
  cash: {
    title: 'Como usar o caixa',
    lines: [
      'No começo do dia, informe o dinheiro da gaveta e toque em "Abrir caixa".',
      'Recebimentos de OS entram sozinhos. Lance despesas e outras entradas em "Novo movimento".',
      'No fim, conte o dinheiro, toque em "Fechar caixa" e digite o valor.',
      'Consulte dias anteriores em "Histórico".',
    ],
  },
  receivables: {
    title: 'Como receber parcelas',
    lines: [
      'Deixe o caixa aberto.',
      'Ache a parcela pelo cliente ou pela situação "Vencidas".',
      'Toque em "Receber", confira o valor e a forma de pagamento e confirme.',
      'Combinou outra data? Use "Reagendar".',
    ],
  },
  clients: {
    title: 'Como cadastrar clientes',
    lines: [
      'Busque antes, para não cadastrar duas vezes.',
      'Toque em "Adicionar cliente", preencha o nome (obrigatório) e o WhatsApp e salve.',
      'Depois, cadastre o veículo em Veículos.',
      CRUD_END,
    ],
  },
  vehicles: {
    title: 'Como cadastrar veículos',
    lines: [
      'Cadastre antes o cliente.',
      'Toque em "Adicionar veículo", escolha o cliente, informe a placa ou o modelo e salve.',
      CRUD_END,
    ],
  },
  products: {
    title: 'Como controlar as peças',
    lines: [
      'Crie os grupos em "Grupos de produtos".',
      'Toque em "Adicionar peça": descrição, grupo e preço de venda são obrigatórios.',
      'Quando chegar mercadoria, use "Movimentar" com "Entrada".',
      'Acompanhe o filtro "Estoque baixo" para saber o que comprar.',
      CRUD_END,
    ],
  },
  groups: {
    title: 'Como organizar os grupos',
    lines: [
      'Crie primeiro o grupo principal, como Filtros (FIL).',
      'Crie o subgrupo escolhendo o principal em "Dentro do grupo".',
      'Depois, cadastre as peças em Produtos.',
      CRUD_END,
    ],
  },
  services: {
    title: 'Como cadastrar serviços',
    lines: ['Toque em "Adicionar serviço", escreva a descrição e o valor e salve.', CRUD_END],
  },
  settings: {
    title: 'Como usar as configurações',
    lines: [
      'Escolha o modo claro ou escuro.',
      {
        text: 'Troque sua senha em "Alterar minha senha".',
        impersonating: false,
      },
      { text: 'Envie a logo e informe as taxas da sua maquininha.', roles: ['owner'] },
      { text: 'Crie o acesso da equipe em "Usuários" e confira a "Auditoria".', roles: ['owner'] },
    ],
  },
  companies: {
    title: 'Como administrar as empresas',
    lines: [
      'Toque em "Adicionar empresa", preencha a oficina e o responsável e salve.',
      'Avise o responsável do e-mail e da senha inicial.',
      'Para dar suporte, use "Acessar" e depois "Voltar para Empresas".',
      'Ajuste recursos em "Funcionalidades".',
    ],
  },
} satisfies Record<string, Topic & { lines: Text[] }>

export type ScreenKey = keyof typeof SCREENS

/** Rota (como declarada no roteador) → passo a passo. */
export const SCREEN_BY_ROUTE: Record<string, ScreenKey> = {
  '/orcamento': 'budget',
  '/login': 'login',
  '/:pathMatch(.*)*': 'notFound',
  '/dashboard': 'dashboard',
  '/work-orders': 'orders',
  '/work-orders/new': 'orderNew',
  '/work-orders/:id': 'order',
  '/work-orders/:id/edit': 'orderEdit',
  '/cash': 'cash',
  '/receivables': 'receivables',
  '/clients': 'clients',
  '/vehicles': 'vehicles',
  '/products': 'products',
  '/product-groups': 'groups',
  '/services': 'services',
  '/settings': 'settings',
  '/companies': 'companies',
}
