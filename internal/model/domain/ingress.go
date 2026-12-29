package domain

import (
	"sync/atomic"
	"time"
)

// IngressData carries every field of an ingress point.
type IngressData struct {
	ID            IngressID
	Kind          string
	Operation     string
	Actor         string
	Rules         []string
	Authorization []string
	Errors        []string
}

// Ingress is an external entry point of a domain.
type Ingress struct {
	id            IngressID
	kind          string
	operation     string
	actor         string
	rules         []string
	authorization []string
	errors        []string

	hashCache atomic.Pointer[string]
}

var ingressKinds = map[string]bool{"http": true, "event": true, "cli": true, "webhook": true}

// NewIngress creates an ingress point.
// @implements(MDL-ING-001#60122bc7)
func NewIngress(d IngressData, now time.Time) (*Ingress, error) {
	if _, err := ParseIngressID(string(d.ID)); err != nil {
		return nil, err
	}
	if !ingressKinds[d.Kind] {
		return nil, Wrap(ErrInvalidKind, "INVALID_INGRESS_KIND", "ingress kind must be http, event, cli or webhook")
	}
	if d.Operation == "" || d.Actor == "" {
		return nil, Wrap(ErrValidation, "INVALID_INGRESS", "operation and actor must not be empty")
	}
	if len(d.Rules) == 0 {
		return nil, Wrap(ErrValidation, "INVALID_INGRESS", "rules must not be empty")
	}
	if len(d.Authorization) == 0 {
		return nil, Wrap(ErrValidation, "INVALID_AUTHORIZATION", "authorization must not be empty")
	}
	ruleSet := map[string]bool{}
	for _, r := range d.Rules {
		ruleSet[r] = true
	}
	for _, a := range d.Authorization {
		if !ruleSet[a] {
			return nil, Wrap(ErrValidation, "INVALID_AUTHORIZATION", "authorization rule "+a+" is not in the rules list")
		}
	}
	return &Ingress{
		id:            d.ID,
		kind:          d.Kind,
		operation:     d.Operation,
		actor:         d.Actor,
		rules:         cloneStrings(d.Rules),
		authorization: cloneStrings(d.Authorization),
		errors:        cloneStrings(d.Errors),
	}, nil
}

// ReconstituteIngress rebuilds an ingress point from trusted storage.
func ReconstituteIngress(d IngressData) *Ingress {
	return &Ingress{
		id:            d.ID,
		kind:          d.Kind,
		operation:     d.Operation,
		actor:         d.Actor,
		rules:         cloneStrings(d.Rules),
		authorization: cloneStrings(d.Authorization),
		errors:        cloneStrings(d.Errors),
	}
}

// Data returns a copy of every field of the ingress point.
func (i *Ingress) Data() IngressData {
	return IngressData{
		ID:            i.id,
		Kind:          i.kind,
		Operation:     i.operation,
		Actor:         i.actor,
		Rules:         cloneStrings(i.rules),
		Authorization: cloneStrings(i.authorization),
		Errors:        cloneStrings(i.errors),
	}
}

func (i *Ingress) ID() IngressID           { return i.id }
func (i *Ingress) Kind() string            { return i.kind }
func (i *Ingress) Operation() string       { return i.operation }
func (i *Ingress) Actor() string           { return i.actor }
func (i *Ingress) Rules() []string         { return cloneStrings(i.rules) }
func (i *Ingress) Authorization() []string { return cloneStrings(i.authorization) }
func (i *Ingress) Errors() []string        { return cloneStrings(i.errors) }
