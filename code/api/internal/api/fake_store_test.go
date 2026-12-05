package api

import "context"

type fakeStore struct {
	list   func(context.Context) ([]Booth, error)
	get    func(context.Context, int64) (Booth, error)
	create func(context.Context, string, BoothInput) (Booth, error)
	update func(context.Context, int64, BoothInput) (Booth, error)
	delete func(context.Context, int64) error
}

func (s fakeStore) ListBooths(ctx context.Context) ([]Booth, error) {
	if s.list != nil {
		return s.list(ctx)
	}
	return nil, nil
}

func (s fakeStore) GetBooth(ctx context.Context, id int64) (Booth, error) {
	if s.get != nil {
		return s.get(ctx, id)
	}
	return Booth{}, ErrNotFound
}

func (s fakeStore) CreateBooth(ctx context.Context, token string, in BoothInput) (Booth, error) {
	if s.create != nil {
		return s.create(ctx, token, in)
	}
	return Booth{}, nil
}

func (s fakeStore) UpdateBooth(ctx context.Context, id int64, in BoothInput) (Booth, error) {
	if s.update != nil {
		return s.update(ctx, id, in)
	}
	return Booth{}, nil
}

func (s fakeStore) DeleteBooth(ctx context.Context, id int64) error {
	if s.delete != nil {
		return s.delete(ctx, id)
	}
	return nil
}
