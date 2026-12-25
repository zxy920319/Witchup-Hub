package desktop

// Parse derives scope exclusively from the operation's typed input.
func Parse(op string, data []byte) (Target, any, error) {
	var dst any
	var t Target
	switch op {
	case "pair":
		dst = new(Pair)
	case "offer":
		dst = new(Offer)
	case "withdraw", "poll", "decline":
		dst = new(Grant)
	case "dispatch", "disconnect", "probe":
		dst = new(Plan)
	case "status", "cancel", "revoke":
		dst = &t
	case "model-once":
		dst = new(Request)
	case "apply-once":
		dst = new(Change)
	case "receipt":
		dst = new(Receipt)
	default:
		return t, nil, Denied
	}
	if Decode(data, dst) != nil {
		return t, nil, Denied
	}
	switch v := dst.(type) {
	case *Pair:
		t = v.Plan.Target
	case *Plan:
		t = v.Target
	case *Offer:
		t = v.Target
	case *Grant:
		t = v.Offer.Target
	case *Request:
		t = v.Grant.Offer.Target
	case *Change:
		t = v.Request.Grant.Offer.Target
	case *Receipt:
		t = v.Target
	}
	return t, dst, nil
}
