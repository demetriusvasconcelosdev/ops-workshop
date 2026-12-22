package application

import (
	"errors"
	"unicode/utf8"
	"workshop/domain"
)

type Parser interface{ Parse(string) (any, error) }
type Course struct {
	Labs   []domain.Lab
	Parser Parser
}

var Missing = errors.New("etapa desconhecida")
var Invalid = errors.New("verifique recuo, tamanho e sintaxe do manifesto")

func (c Course) Catalog() []domain.Lab {
	labs := append([]domain.Lab(nil), c.Labs...)
	for i := range labs {
		labs[i].Rules = nil
	}
	return labs
}
func (c Course) Check(index int, src string) (domain.Result, error) {
	if index < 0 || index >= len(c.Labs) {
		return domain.Result{}, Missing
	}
	if src == "" || utf8.RuneCountInString(src) > 6000 {
		return domain.Result{}, Invalid
	}
	v, e := c.Parser.Parse(src)
	if e != nil {
		return domain.Result{}, Invalid
	}
	return c.Labs[index].Evaluate(v), nil
}
