package services

import (
	"sync"
	"testing"

	"go-microservice/models"
)

func TestUserService_CRUD(t *testing.T) {
	s := NewUserService()

	// Create
	u1 := models.User{Name: "Alice", Email: "alice@example.com"}
	created := s.Create(u1)
	if created == nil {
		t.Fatalf("Create returned nil")
	}
	if created.ID == 0 {
		t.Fatalf("expected non-zero ID")
	}
	if created.Name != u1.Name || created.Email != u1.Email {
		t.Fatalf("created user mismatch: %+v", created)
	}

	// GetByID
	got, err := s.GetByID(created.ID)
	if err != nil {
		t.Fatalf("GetByID returned error: %v", err)
	}
	if got == nil || got.ID != created.ID {
		t.Fatalf("GetByID mismatch: %+v", got)
	}

	// Update
	u2 := models.User{Name: "Alice2", Email: "alice2@example.com"}
	updated, err := s.Update(created.ID, u2)
	if err != nil {
		t.Fatalf("Update returned error: %v", err)
	}
	if updated == nil || updated.Name != u2.Name || updated.Email != u2.Email {
		t.Fatalf("Update mismatch: %+v", updated)
	}

	// Delete
	if err := s.Delete(created.ID); err != nil {
		t.Fatalf("Delete returned error: %v", err)
	}

	// Get after delete
	if _, err := s.GetByID(created.ID); err == nil {
		t.Fatalf("expected error after delete")
	}
}

func TestUserService_ConcurrentCreates(t *testing.T) {
	s := NewUserService()

	const n = 200
	var wg sync.WaitGroup
	wg.Add(n)

	ids := make(chan int, n)

	for i := 0; i < n; i++ {
		i := i
		go func() {
			defer wg.Done()
			u := models.User{Name: "U", Email: "u" + string(rune('a'+(i%26))) + "@x"}
			created := s.Create(u)
			if created != nil {
				ids <- created.ID
			}
		}()
	}

	wg.Wait()
	close(ids)

	seen := map[int]bool{}
	for id := range ids {
		if id == 0 {
			t.Fatalf("got zero id")
		}
		if seen[id] {
			t.Fatalf("duplicate id: %d", id)
		}
		seen[id] = true
	}
}
