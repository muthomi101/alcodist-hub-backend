package repository

import (
	"context"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"

	"razorblog-backend/internal/models/author"
	"razorblog-backend/internal/models/blog"
	commentmodels "razorblog-backend/internal/models/comment"
	sharemodels "razorblog-backend/internal/models/share"
)

type IBlogRepository interface {
	Create(ctx context.Context, b *blog.Blog) (*blog.Blog, error)
	GetByID(ctx context.Context, id primitive.ObjectID) (*blog.Blog, error)
	Update(ctx context.Context, id primitive.ObjectID, update bson.M) (*blog.Blog, error)
	Delete(ctx context.Context, id primitive.ObjectID) error
	List(ctx context.Context, limit int64, skip int64) ([]*blog.Blog, error)
	ListByAuthor(ctx context.Context, authorID primitive.ObjectID) ([]*blog.Blog, error)
	IncrementReaders(ctx context.Context, id primitive.ObjectID) error
	LikeBlog(ctx context.Context, blogID, userID primitive.ObjectID) error
	UnlikeBlog(ctx context.Context, blogID, userID primitive.ObjectID) error
}

type IAuthorRepository interface {
	CreateAuthor(a *author.Author) (*author.Author, error)
	GetAuthorByID(id primitive.ObjectID) (*author.Author, error)
	GetAuthorByEmail(email string) (*author.Author, error)
	UpdateAuthor(id primitive.ObjectID, update bson.M) error
	DeleteAuthor(id primitive.ObjectID) error
}

type ICommentRepository interface {
	Create(ctx context.Context, cmt *commentmodels.Comment) (*commentmodels.Comment, error)
	List(ctx context.Context, blogID primitive.ObjectID, limit, skip int64) ([]*commentmodels.Comment, error)
	Like(ctx context.Context, commentID primitive.ObjectID, username string) (*commentmodels.Comment, error)
	Delete(ctx context.Context, commentID primitive.ObjectID) error
}

type IShareRepository interface {
	Create(ctx context.Context, s *sharemodels.Share) (*sharemodels.Share, error)
	List(ctx context.Context, blogID primitive.ObjectID) ([]*sharemodels.Share, error)
}

// Compile-time checks that concrete implementations satisfy the interfaces.
var (
	_ IBlogRepository    = (*BlogRepository)(nil)
	_ IAuthorRepository  = (*AuthorRepository)(nil)
	_ ICommentRepository = (*CommentRepository)(nil)
	_ IShareRepository   = (*ShareRepository)(nil)
)
