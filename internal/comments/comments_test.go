package comments

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/grimdork/karu"
	"github.com/grimdork/nous/internal/database"
)

func TestCommentPath(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"", "comments"},
		{"/", "comments"},
		{"/about/", "comments/about"},
		{"blog/first-post", "comments/blog/first-post"},
	}
	for _, tc := range tests {
		if got := CommentPath(tc.in); got != tc.want {
			t.Errorf("CommentPath(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestCommentsServiceLifecycle(t *testing.T) {
	dsn := filepath.Join(t.TempDir(), "comments.db")
	db, err := database.Open(dsn)
	if err != nil {
		t.Fatalf("opening db: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	if err := db.RunMigrations(); err != nil {
		t.Fatalf("running migrations: %v", err)
	}

	svc, err := New(db, db.Driver, dsn)
	if err != nil {
		t.Fatalf("creating comment service: %v", err)
	}
	t.Cleanup(func() { svc.Close() })

	ctx := context.Background()
	if err := svc.Migrate(ctx); err != nil {
		t.Fatalf("migrating karu: %v", err)
	}

	uid1, err := svc.GetUserID(ctx, "Alice", "alice@example.com", "127.0.0.1")
	if err != nil {
		t.Fatalf("GetUserID 1: %v", err)
	}
	uid2, err := svc.GetUserID(ctx, "Alice", "alice@example.com", "127.0.0.1")
	if err != nil {
		t.Fatalf("GetUserID 2: %v", err)
	}
	if uid1 != uid2 {
		t.Fatalf("expected same user ID for same email+ip, got %s vs %s", uid1, uid2)
	}

	path := CommentPath("/hello-world/")
	created, err := svc.CreateThread(ctx, path, uid1, "Alice", "First comment", "comments:rw")
	if err != nil {
		t.Fatalf("CreateThread: %v", err)
	}
	thread, ok := created.(*karu.Post)
	if !ok || thread.ID == "" {
		t.Fatalf("unexpected thread result: %#v", created)
	}

	inPath, err := svc.ParentInPath(ctx, thread.ID, path)
	if err != nil || !inPath {
		t.Fatalf("ParentInPath = (%v, %v), want (true, nil)", inPath, err)
	}

	if _, err := svc.CreatePost(ctx, thread.ID, uid1, "Reply here", "comments:rw"); err != nil {
		t.Fatalf("CreatePost: %v", err)
	}

	raw, err := svc.FetchPosts(ctx, path)
	if err != nil {
		t.Fatalf("FetchPosts: %v", err)
	}
	posts, ok := raw.([]*karu.Post)
	if !ok || len(posts) != 1 {
		t.Fatalf("expected 1 thread, got %#v", raw)
	}
	if len(posts[0].Children) != 1 || posts[0].Children[0].Content != "Reply here" {
		t.Fatalf("expected 1 child reply, got %#v", posts[0].Children)
	}
}
