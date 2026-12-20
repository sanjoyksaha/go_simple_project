package category

type CategoryRepo interface {
	FindAll() ([]Category, error)
	Create(category Category) error
	FindByID(id string) (Category, error)
}
