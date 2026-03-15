package model

import "go.mongodb.org/mongo-driver/bson/primitive"

type Product struct {
	ID           primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Name         string             `bson:"name" json:"name"`
	Category     string             `bson:"category" json:"category"`
	Calories100g float64            `bson:"calories_100g" json:"calories_100g"`
	Protein100g  float64            `bson:"protein_100g" json:"protein_100g"`
	Fat100g      float64            `bson:"fat_100g" json:"fat_100g"`
	Carbs100g    float64            `bson:"carbs_100g" json:"carbs_100g"`
}
