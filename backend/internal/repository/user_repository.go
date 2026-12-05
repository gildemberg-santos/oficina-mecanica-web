package repository

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type User struct {
	ID           bson.ObjectID `bson:"_id,omitempty" json:"id"`
	Name         string        `bson:"name" json:"name"`
	Email        string        `bson:"email" json:"email"`
	PasswordHash string        `bson:"passwordHash" json:"-"`
	Role         string        `bson:"role" json:"role"`
	Active       bool          `bson:"active" json:"active"`
	CreatedAt    time.Time     `bson:"createdAt" json:"createdAt"`
	UpdatedAt    time.Time     `bson:"updatedAt" json:"updatedAt"`
	LastLoginAt  *time.Time    `bson:"lastLoginAt,omitempty" json:"lastLoginAt,omitempty"`
}

type Session struct {
	ID            bson.ObjectID `bson:"_id,omitempty"`
	UserID        bson.ObjectID `bson:"userId"`
	TokenHash     string        `bson:"tokenHash"`
	CreatedAt     time.Time     `bson:"createdAt"`
	ExpiresAt     time.Time     `bson:"expiresAt"`
	IdleExpiresAt time.Time     `bson:"idleExpiresAt"`
	RevokedAt     *time.Time    `bson:"revokedAt,omitempty"`
	UserAgent     string        `bson:"userAgent,omitempty"`
}

type UserRepository struct {
	users    *mongo.Collection
	sessions *mongo.Collection
}

func NewUserRepository(db *mongo.Database) *UserRepository {
	return &UserRepository{users: db.Collection("users"), sessions: db.Collection("sessions")}
}

func (r *UserRepository) EnsureIndexes(ctx context.Context) error {
	_, err := r.users.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "email", Value: 1}}, Options: options.Index().SetUnique(true)},
	})
	if err != nil {
		return err
	}
	_, err = r.sessions.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "tokenHash", Value: 1}}, Options: options.Index().SetUnique(true)},
		{Keys: bson.D{{Key: "userId", Value: 1}}},
		{Keys: bson.D{{Key: "expiresAt", Value: 1}}, Options: options.Index().SetExpireAfterSeconds(0)},
	})
	return err
}

func (r *UserRepository) Count(ctx context.Context) (int64, error) {
	return r.users.CountDocuments(ctx, bson.D{})
}

func (r *UserRepository) Create(ctx context.Context, u User) (User, error) {
	u.ID = bson.NewObjectID()
	u.CreatedAt = time.Now().UTC()
	u.UpdatedAt = u.CreatedAt
	_, err := r.users.InsertOne(ctx, u)
	return u, err
}

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (User, error) {
	var u User
	err := r.users.FindOne(ctx, bson.M{"email": email}).Decode(&u)
	return u, err
}

func (r *UserRepository) FindByID(ctx context.Context, id bson.ObjectID) (User, error) {
	var u User
	err := r.users.FindOne(ctx, bson.M{"_id": id}).Decode(&u)
	return u, err
}

func (r *UserRepository) List(ctx context.Context) ([]User, error) {
	cur, err := r.users.Find(ctx, bson.D{}, options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}}))
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	var out []User
	if err := cur.All(ctx, &out); err != nil {
		return nil, err
	}
	if out == nil {
		out = []User{}
	}
	return out, nil
}

func (r *UserRepository) UpdateLogin(ctx context.Context, id bson.ObjectID) error {
	now := time.Now().UTC()
	_, err := r.users.UpdateByID(ctx, id, bson.M{"$set": bson.M{"lastLoginAt": now, "updatedAt": now}})
	return err
}

func (r *UserRepository) CreateSession(ctx context.Context, s Session) error {
	s.ID = bson.NewObjectID()
	_, err := r.sessions.InsertOne(ctx, s)
	return err
}

func (r *UserRepository) FindSessionByHash(ctx context.Context, hash string) (Session, error) {
	var s Session
	err := r.sessions.FindOne(ctx, bson.M{"tokenHash": hash, "revokedAt": nil}).Decode(&s)
	return s, err
}

func (r *UserRepository) RevokeSession(ctx context.Context, hash string) error {
	now := time.Now().UTC()
	_, err := r.sessions.UpdateOne(ctx, bson.M{"tokenHash": hash}, bson.M{"$set": bson.M{"revokedAt": now}})
	return err
}

func (r *UserRepository) TouchSession(ctx context.Context, hash string, idleExpiresAt time.Time) error {
	_, err := r.sessions.UpdateOne(ctx, bson.M{"tokenHash": hash}, bson.M{"$set": bson.M{"idleExpiresAt": idleExpiresAt}})
	return err
}
