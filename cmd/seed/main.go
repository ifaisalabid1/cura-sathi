// Command seed fills an empty development database with made-up demo content,
// so the public pages have something to show. It never runs in production.
package main

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ifaisalabid1/cura-sathi/internal/config"
	"github.com/ifaisalabid1/cura-sathi/internal/database"
	"github.com/ifaisalabid1/cura-sathi/internal/media"
)

//go:embed demo.sql
var demoSQL string

// photo is a free Unsplash photo for one record. Unsplash's licence allows
// use without permission or payment.
type photo struct {
	table, slug, id, alt string
}

var photos = []photo{
	{"specialties", "cardiac-sciences", "1504439468489-c8920d796a29", "Surgeons operating in a cardiac theatre"},
	{"specialties", "oncology", "1579154204601-01588f351e67", "A hospital laboratory with analysers along both walls"},
	{"specialties", "orthopaedics", "1530497610245-94d3c16cda28", "An X-ray of a hand on a light box"},
	{"specialties", "neurosciences", "1559757148-5c350d0d3c56", "A teaching model of the human brain"},
	{"specialties", "organ-transplant", "1581595220892-b0739db3ba8c", "Two surgeons in gowns and masks during an operation"},
	{"specialties", "gastroenterology", "1551076805-e1869033e561", "A bright, empty operating theatre"},
	{"specialties", "fertility", "1584515933487-779824d29309", "A carer holding a patient's hands"},
	{"specialties", "urology", "1516549655169-df83a0774514", "An operating table under surgical lights"},
	{"hospitals", "kalindi-multispecialty-institute", "1587351021759-3e566b6af7cc", "The glass front of a modern hospital"},
	{"hospitals", "konkan-quaternary-care-centre", "1519494026892-80bbd2d6fd0d", "A hospital reception desk"},
	{"hospitals", "coromandel-heart-and-transplant-hospital", "1586773860418-d37222d8fce3", "A red-brick hospital building"},
	{"hospitals", "bengaluru-neuro-and-oncology-institute", "1586773860383-dab5f3bc1bcc", "An aerial view of a hospital campus"},
	{"hospitals", "eastern-medical-foundation-hospital", "1538108149393-fbbd81895907", "A clean hospital ward with blue curtains"},
	{"hospitals", "deccan-advanced-specialty-hospital", "1519494080410-f9aa76cb4283", "A single patient room with a bed by the window"},
	{"hospitals", "yamuna-heart-and-cancer-centre", "1516549655169-df83a0774514", "An operating table under surgical lights"},
	{"doctors", "dr-arvind-deshmukh", "1612349317150-e413f6a5b16d", "Portrait of Dr Arvind Deshmukh"},
	{"doctors", "dr-meenakshi-sundaram", "1594824476967-48c8b964273f", "Portrait of Dr Meenakshi Sundaram"},
	{"doctors", "dr-siddharth-banerjee", "1622253692010-333f2da6031d", "Portrait of Dr Siddharth Banerjee"},
	{"doctors", "dr-kavita-rao", "1559839734-2b71ea197ec2", "Portrait of Dr Kavita Rao"},
	{"doctors", "dr-rajeshwar-kulkarni", "1537368910025-700350fe46c7", "Portrait of Dr Rajeshwar Kulkarni"},
	{"doctors", "dr-anjali-menon", "1651008376811-b90baee60c1f", "Portrait of Dr Anjali Menon"},
	{"doctors", "dr-vikram-nair", "1582750433449-648ed127bb54", "Portrait of Dr Vikram Nair"},
	{"articles", "indian-medical-visa-guide", "1436491865332-7a61a109cc05", "An aeroplane wing above the clouds"},
	{"articles", "choosing-an-accredited-hospital", "1538108149393-fbbd81895907", "A clean hospital ward with blue curtains"},
	{"articles", "getting-a-second-opinion", "1576091160399-112ba8d25d1d", "A doctor in a white coat using a phone"},
}

func main() {
	if err := run(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	if cfg.Env == config.Production {
		return errors.New("demo content is for development only")
	}

	pool, err := database.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer pool.Close()

	var specialties int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM specialties").Scan(&specialties); err != nil {
		return err
	}

	if specialties > 0 {
		return errors.New("the catalog already has content; seed only an empty database")
	}

	if err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, demoSQL)
		return err
	}); err != nil {
		return fmt.Errorf("insert demo content: %w", err)
	}

	fmt.Println("Added the demo catalog, articles and questions. Adding photos…")

	images := media.NewService(pool, slog.New(slog.DiscardHandler), media.Config{
		Endpoint:        cfg.Storage.Endpoint,
		AccessKeyID:     cfg.Storage.AccessKeyID,
		SecretAccessKey: cfg.Storage.SecretAccessKey,
		ImagesBucket:    cfg.Storage.ImagesBucket,
		ImagesURL:       cfg.Storage.ImagesURL,
		ResizeImages:    cfg.Storage.ResizeImages,
		ReportsBucket:   cfg.Storage.ReportsBucket,
	})

	// The same photo is uploaded once, however many records use it.
	uploaded := map[string]int64{}
	client := &http.Client{Timeout: time.Minute}

	for _, p := range photos {
		id, ok := uploaded[p.id]
		if !ok {
			id, err = upload(ctx, client, images, p)
			if err != nil {
				return fmt.Errorf("photo for %s %s: %w", p.table, p.slug, err)
			}

			uploaded[p.id] = id
		}

		if err := setImage(ctx, pool, p.table, p.slug, id); err != nil {
			return err
		}

		fmt.Printf("  %s/%s\n", p.table, p.slug)
	}

	fmt.Println("Done.")

	return nil
}

// upload downloads a photo 1600 pixels wide and adds it to the image library.
func upload(ctx context.Context, client *http.Client, images *media.Service, p photo) (int64, error) {
	url := "https://images.unsplash.com/photo-" + p.id + "?w=1600&q=75&fm=jpg"

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, err
	}

	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("download %s: %s", url, resp.Status)
	}

	image, err := images.UploadImage(ctx, media.UploadInput{File: io.LimitReader(resp.Body, 20<<20), Alt: p.alt})
	if err != nil {
		return 0, err
	}

	return image.ID, nil
}

// setImage links an image to a record. The table name comes from the photos
// list above, never from input.
func setImage(ctx context.Context, pool *pgxpool.Pool, table, slug string, imageID int64) error {
	sql := "UPDATE " + pgx.Identifier{table}.Sanitize() + " SET image_id = $1 WHERE slug = $2"

	tag, err := pool.Exec(ctx, sql, imageID, slug)
	if err != nil {
		return err
	}

	if tag.RowsAffected() != 1 {
		return fmt.Errorf("no %s record has the slug %q", table, slug)
	}

	return nil
}
