package tlpack

func (r *Registry) acceptsPlan(p *Plan) bool {
	if p == nil || r == nil {
		return false
	}
	if uint(p.index) < uint(len(r.plans)) && r.plans[p.index] == p {
		return true
	}
	target, ok := r.Plan(p.Constructor)
	return ok && target.sameDeclaration(p)
}

// ValidateObject checks the entire supplied value using the active declarations.
// Equivalent plans from a separately compiled registry remain valid.
func (r *Registry) ValidateObject(obj *Object) error {
	if r == nil {
		return ErrRegistry
	}
	e := encoder{registry: r}
	return e.object(obj)
}

// EncodeTo appends the boxed wire after checking each plan against this registry.
func (r *Registry) EncodeTo(dst []byte, obj *Object) ([]byte, error) {
	if r == nil {
		return nil, ErrRegistry
	}
	if dst == nil {
		return encodeWithRegistry(obj, r)
	}
	return appendObject(dst, obj, r)
}
