package database

import "testing"

func TestCreateAndGetUser(t *testing.T) {
	db := newTestDB(t)
	created := createTestUser(t, db)

	if created.ID == 0 {
		t.Fatal("user id is 0")
	}
	if created.Email != "admin@test.com" {
		t.Fatalf("expected admin@test.com, got %s", created.Email)
	}

	got, err := db.GetUserByID(created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Email != created.Email {
		t.Fatalf("expected %s, got %s", created.Email, got.Email)
	}
}

func TestGetUserByEmail(t *testing.T) {
	db := newTestDB(t)
	createTestUser(t, db)

	u, err := db.GetUserByEmail("admin@test.com")
	if err != nil {
		t.Fatal(err)
	}
	if u == nil {
		t.Fatal("user is nil")
	}
	if u.Email != "admin@test.com" {
		t.Fatalf("expected admin@test.com, got %s", u.Email)
	}
}

func TestListUsers(t *testing.T) {
	db := newTestDB(t)
	createTestUser(t, db)

	users, err := db.ListUsers()
	if err != nil {
		t.Fatal(err)
	}
	if len(users) != 1 {
		t.Fatalf("expected 1 user, got %d", len(users))
	}
}

func TestUpdateUserRole(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)

	if err := db.UpdateUserRole(u.ID, "admin"); err != nil {
		t.Fatal(err)
	}

	got, err := db.GetUserByID(u.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Role != "admin" {
		t.Fatalf("expected admin, got %s", got.Role)
	}
}

func TestUpdateUser(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)

	u.DisplayName = "Updated Name"
	u.Email = "updated@test.com"
	if err := db.UpdateUser(u); err != nil {
		t.Fatal(err)
	}

	got, _ := db.GetUserByID(u.ID)
	if got.DisplayName != "Updated Name" {
		t.Fatalf("expected Updated Name, got %s", got.DisplayName)
	}
	if got.Email != "updated@test.com" {
		t.Fatalf("expected updated@test.com, got %s", got.Email)
	}
}

func TestUpdateUserPassword(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)

	newHash := "$2a$10$newhashvalue1234567890123456789012345678901"
	if err := db.UpdateUserPassword(u.ID, newHash); err != nil {
		t.Fatal(err)
	}

	got, _ := db.GetUserByID(u.ID)
	if got.PasswordHash != newHash {
		t.Fatalf("expected new hash, got %s", got.PasswordHash)
	}
}

func TestDeleteUser(t *testing.T) {
	db := newTestDB(t)
	u := createTestUser(t, db)

	if err := db.DeleteUser(u.ID); err != nil {
		t.Fatal(err)
	}

	_, err := db.GetUserByID(u.ID)
	if err == nil {
		t.Fatal("expected error for deleted user")
	}
}
