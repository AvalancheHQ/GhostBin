package repositories

import (
	"context"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

func setupBenchmarkRedis(b *testing.B) (*redis.Client, *miniredis.Miniredis) {
	mr, err := miniredis.Run()
	if err != nil {
		b.Fatalf("Failed to start miniredis: %v", err)
	}

	client := redis.NewClient(&redis.Options{
		Addr: mr.Addr(),
	})

	return client, mr
}

func BenchmarkGetNewPasteID(b *testing.B) {
	client, mr := setupBenchmarkRedis(b)
	defer mr.Close()
	defer client.Close()

	repo := NewPasteRepository(client)
	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = repo.GetNewPasteID(ctx)
	}
}

func BenchmarkCreatePaste(b *testing.B) {
	client, mr := setupBenchmarkRedis(b)
	defer mr.Close()
	defer client.Close()

	repo := NewPasteRepository(client)
	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = repo.CreatePaste(ctx, "testpaste", 3600, 10, 0, "")
	}
}

func BenchmarkIsPasteExist(b *testing.B) {
	client, mr := setupBenchmarkRedis(b)
	defer mr.Close()
	defer client.Close()

	repo := NewPasteRepository(client)
	ctx := context.Background()

	// Setup: create a paste
	_ = repo.CreatePaste(ctx, "existingpaste", 3600, 10, 0, "")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = repo.IsPasteExist(ctx, "existingpaste")
	}
}

func BenchmarkGetPaste(b *testing.B) {
	client, mr := setupBenchmarkRedis(b)
	defer mr.Close()
	defer client.Close()

	repo := NewPasteRepository(client)
	ctx := context.Background()

	// Setup: create a paste with many reads
	_ = repo.CreatePaste(ctx, "testpaste", 3600, 1000, 0, "")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = repo.GetPaste(ctx, "testpaste")
	}
}

func BenchmarkSecretMatch(b *testing.B) {
	client, mr := setupBenchmarkRedis(b)
	defer mr.Close()
	defer client.Close()

	repo := NewPasteRepository(client)
	ctx := context.Background()

	// Setup: create a paste with secret
	_ = repo.CreatePaste(ctx, "secretpaste", 3600, 10, 0, "mysecret123")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = repo.SecretMatch(ctx, "secretpaste", "mysecret123")
	}
}
