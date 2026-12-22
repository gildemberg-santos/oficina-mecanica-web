// Package ids gera identificadores únicos.
package ids

import "go.mongodb.org/mongo-driver/v2/bson"

// New devolve um identificador hexadecimal de 24 caracteres.
func New() string { return bson.NewObjectID().Hex() }
