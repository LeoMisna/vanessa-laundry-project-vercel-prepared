package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/caesar-john/vanessa-laundry-project/internal/config"
	"github.com/caesar-john/vanessa-laundry-project/internal/database"
	"github.com/caesar-john/vanessa-laundry-project/internal/repository"
	"github.com/caesar-john/vanessa-laundry-project/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	owners := make([]repository.OwnerCredential, 2)
	for i := range owners {
		prefix := fmt.Sprintf("OWNER_%d_", i+1)
		owners[i].Name = strings.TrimSpace(os.Getenv(prefix + "NAME"))
		owners[i].Username = strings.TrimSpace(os.Getenv(prefix + "USERNAME"))
		password := os.Getenv(prefix + "PASSWORD")
		if owners[i].Name == "" || len(owners[i].Name) > 60 ||
			owners[i].Username == "" || len(owners[i].Username) > 30 {
			log.Fatalf("%sNAME wajib (maksimal 60 karakter) dan %sUSERNAME wajib (maksimal 30 karakter)", prefix, prefix)
		}
		hash, err := service.HashPassword(password)
		if err != nil {
			log.Fatalf("%sPASSWORD tidak valid: %v", prefix, err)
		}
		owners[i].Hash = hash
	}
	if strings.EqualFold(owners[0].Username, owners[1].Username) {
		log.Fatal(errors.New("username kedua pemilik harus berbeda"))
	}
	ctx := context.Background()
	db, err := database.Open(ctx, cfg.DatabaseDSN)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if err := repository.NewAuth(db).UpsertOwners(ctx, owners); err != nil {
		log.Fatal(err)
	}
	log.Println("Dua akun pemilik berhasil disiapkan")
}
