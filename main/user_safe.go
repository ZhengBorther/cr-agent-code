package main

// UserParams groups user creation inputs so the call site remains readable.
type UserParams struct {
	ID      string
	Name    string
	Age     int
	Address string
	Phone   string
	Email   string
}

func newSafeUser(params UserParams) *User {
	return &User{
		ID:      params.ID,
		Name:    params.Name,
		Age:     params.Age,
		Address: params.Address,
		Phone:   params.Phone,
		Email:   params.Email,
	}
}
