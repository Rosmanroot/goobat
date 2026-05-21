package utils 

import (
	"bytes"
	"encoding/json"
	"net/http"
	"github.com/gieart87/gotoko/app/models"
	"gorm.io/gorm"
)


func GetSmartSearch(keyword string) ([]string, error) {
	jsonData, _ := json.Marshal(map[string]string{
		"keyword": keyword,
	})

	resp, err := http.Post("http://localhost:8000/search", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result struct {
		Results []string `json:"results"`
	}
	json.NewDecoder(resp.Body).Decode(&result)

	return result.Results, nil
}

func SyncAI(db *gorm.DB) error {
	var products []models.Product
	if err := db.Find(&products).Error; err != nil {
		return err
	}

	type ProductItem struct {
		Name string `json:"name"`
		Desc string `json:"desc"`
	}
	
	type SyncPayload struct {
		Products []ProductItem `json:"products"`
	}

	var payload SyncPayload
	for _, p := range products {
		payload.Products = append(payload.Products, ProductItem{
			Name: p.Name,
		})
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	resp, err := http.Post("http://localhost:8000/sync", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	return nil
}