package domain

// Page escolhe uma página de uma listagem. Size zero traz a lista inteira.
type Page struct {
	Number int
	Size   int
}

// List é o resultado de uma listagem: os itens da página e o total do filtro.
type List[T any] struct {
	Items []T
	Total int64
}

// Paginate recorta a página de uma lista já carregada.
func Paginate[T any](items []T, p Page) List[T] {
	out := List[T]{Items: items, Total: int64(len(items))}
	if p.Size > 0 {
		start := min((p.Number-1)*p.Size, len(items))
		out.Items = items[start:min(start+p.Size, len(items))]
	}
	return out
}
