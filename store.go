package main

type URLStore interface {
	Save(shortCode string, longURL string) error
	Get(shortCode string) (string, error)
}