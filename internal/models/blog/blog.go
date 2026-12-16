package blog

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
	"time"
)

type DocumentType string

const (
	TypeBlog      DocumentType = "blog"
	TypeTDD       DocumentType = "tdd"
	TypeCaseStudy DocumentType = "case_study"
)

// AllTypes returns the set of valid document types.
var AllTypes = map[DocumentType]struct{}{
	TypeBlog:      {},
	TypeTDD:       {},
	TypeCaseStudy: {},
}

// NormalizeType maps frontend-facing type values (e.g. "case study") to the
// canonical backend value ("case_study"). Returns the input unchanged if it's
// already canonical or unknown.
func NormalizeType(t DocumentType) DocumentType {
	switch t {
	case "case study":
		return TypeCaseStudy
	default:
		return t
	}
}

// IsValid reports whether t is one of the defined document types.
func (t DocumentType) IsValid() bool {
	_, ok := AllTypes[t]
	return ok
}

type Blog struct {
	ID        primitive.ObjectID   `bson:"_id,omitempty" json:"id"`
	AuthorID  primitive.ObjectID   `bson:"author_id" json:"author_id"`
	Title     string               `bson:"title" json:"title"`
	Content   string               `bson:"content" json:"content"`
	ImageURL  string               `bson:"image_url,omitempty" json:"image_url"`
	Type      DocumentType         `bson:"type" json:"type"` // New: blog, tdd, or case_study
	Category  string               `bson:"category" json:"category"`
	Metadata  map[string]string    `bson:"metadata,omitempty" json:"metadata,omitempty"` // e.g. { tech_stack: "..." }
	Readers   int                  `bson:"readers" json:"readers"`
	CreatedAt time.Time            `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time            `bson:"updated_at" json:"updated_at"`
	Likes     []primitive.ObjectID `bson:"likes,omitempty" json:"likes,omitempty"`
}
