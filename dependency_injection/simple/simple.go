package simple

import "errors"

type SimpleRepository struct {
	Error bool
}

type SimpleService struct {
	*SimpleRepository
}

func NewSimpleRepository(isError bool) *SimpleRepository {
	// disebut sebagai Provider (dalam bentuk function, intinya itu objectnya)
	return &SimpleRepository{
		Error: isError,
	}
}

func NewSimpleService(repository *SimpleRepository) (*SimpleService, error) {
	// disebut sebagai Provider
	if repository.Error {
		return nil, errors.New("failed to create service")
	}

	return &SimpleService{
		SimpleRepository: repository,
	}, nil
}
