package repository

type Change struct {
	SHA     string
	PR      int
	Rewrite bool
}
