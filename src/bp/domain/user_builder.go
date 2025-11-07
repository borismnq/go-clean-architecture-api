package domain

// UserBuilder demonstrates the builder pattern for constructing User objects
type UserBuilder struct {
	user User
}

// NewUserBuilder creates a new UserBuilder instance
func NewUserBuilder() *UserBuilder {
	return &UserBuilder{
		user: User{
			IsActive: true,
			Metadata: make(map[string]interface{}),
		},
	}
}

// WithID sets the user ID
func (b *UserBuilder) WithID(id string) *UserBuilder {
	b.user.ID = id
	return b
}

// WithEmail sets the user email
func (b *UserBuilder) WithEmail(email string) *UserBuilder {
	b.user.Email = email
	return b
}

// WithName sets the user name
func (b *UserBuilder) WithName(name string) *UserBuilder {
	b.user.Name = name
	return b
}

// WithMetadata adds metadata to the user
func (b *UserBuilder) WithMetadata(key string, value interface{}) *UserBuilder {
	b.user.Metadata[key] = value
	return b
}

// Build returns the constructed User
func (b *UserBuilder) Build() User {
	return b.user
}
