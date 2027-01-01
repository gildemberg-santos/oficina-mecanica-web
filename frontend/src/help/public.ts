import type { Topic } from './types'

/** Textos das páginas sem login, lidas pelo cliente da oficina. Nada interno ou técnico aqui. */
export const PUBLIC_TOPICS = {
  'public.budget': {
    title: 'O que é este orçamento',
    lines: [
      'É a lista do que a oficina propõe fazer no seu veículo, com os preços. Nada disso é autorizado antes da sua resposta.',
      '"Válido até" é o último dia para responder. Depois dele, peça um novo orçamento à oficina.',
      'Quem tiver este link consegue responder. Só repasse para quem pode decidir por você.',
    ],
  },
  'public.items': {
    title: 'Como escolher os itens',
    lines: [
      'Todos os itens começam marcados. Toque em um item para desmarcar o que você não quer fazer agora.',
      '"Peça" é um produto; "Serviço" é o trabalho. Em cada linha aparecem a quantidade, o preço de cada um e o total.',
      '"Total aprovado" soma só o que está marcado.',
    ],
  },
  'public.note': {
    title: 'Recado para a oficina',
    lines: [
      'É opcional. Use para avisar algo curto, como o melhor horário para falar com você (até 200 letras).',
      'O recado vai junto com a sua resposta, quando você aprova ou recusa.',
    ],
  },
  'public.answer': {
    title: 'Aprovar ou recusar',
    lines: [
      '"Aprovar tudo" autoriza todos os itens. Se você desmarcar algum, o botão vira "Aprovar itens marcados" e os outros ficam de fora.',
      '"Recusar orçamento": nenhum item será feito e o orçamento é encerrado.',
      'Antes de enviar, aparece uma confirmação. Depois de confirmar, não dá para mudar por aqui: fale com a oficina.',
      'Se você tiver pressa, vale também ligar para a oficina depois de responder.',
    ],
  },
  'public.closed': {
    title: 'O que significa este aviso',
    lines: [
      '"Orçamento aprovado", "aprovado em parte" ou "recusado": sua resposta já foi registrada. Para mudar algo, fale com a oficina.',
      '"Venceu": o prazo para responder acabou. Peça um novo à oficina.',
      '"A oficina alterou": este link ficou antigo. Peça o novo link.',
      '"Encerrado": a oficina fechou este orçamento. Fale com ela se precisar.',
    ],
  },
  'public.phone': {
    title: 'Falar com a oficina',
    lines: [
      'Toque no número para ligar. Use para tirar dúvidas sobre preço, prazo ou o que será feito, antes de responder.',
    ],
  },
  'public.error': {
    title: 'O orçamento não abriu',
    lines: [
      'Confira sua internet e toque em "Tentar de novo".',
      'Se aparecer que o link é inválido ou foi cancelado, peça um novo link à oficina. Copie o endereço inteiro, até o fim.',
    ],
  },
  'login.email': {
    title: 'E-mail de acesso',
    lines: ['É o e-mail cadastrado para você no sistema. Contas não são criadas por esta tela.'],
  },
  'login.password': {
    title: 'Senha',
    lines: [
      'É a senha do seu usuário. Maiúsculas e minúsculas fazem diferença.',
      'Esqueceu a senha? Não há recuperação por e-mail. Funcionário: peça ao dono da oficina. Dono: peça ao suporte do sistema.',
      'Depois de várias tentativas erradas, aguarde alguns minutos para tentar de novo.',
    ],
  },
} satisfies Record<string, Topic>
