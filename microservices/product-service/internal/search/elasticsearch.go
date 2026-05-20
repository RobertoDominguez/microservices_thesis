package search

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"

	"product-service/internal/config"
	"product-service/internal/models"

	"github.com/elastic/go-elasticsearch/v8"
)

type ElasticsearchClient struct {
	client *elasticsearch.Client
	index  string
}

func NewElasticsearchClient(cfg config.Config) (*ElasticsearchClient, error) {
	client, err := elasticsearch.NewClient(elasticsearch.Config{
		Addresses: []string{cfg.ElasticsearchURL},
	})
	if err != nil {
		return nil, err
	}

	es := &ElasticsearchClient{
		client: client,
		index:  cfg.ElasticsearchIndex,
	}

	_ = es.EnsureIndex(context.Background())

	return es, nil
}

func (e *ElasticsearchClient) EnsureIndex(ctx context.Context) error {
	res, err := e.client.Indices.Exists([]string{e.index}, e.client.Indices.Exists.WithContext(ctx))
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.StatusCode == 200 {
		return nil
	}

	mapping := `{
		"mappings": {
			"properties": {
				"id": { "type": "integer" },
				"seller_id": { "type": "integer" },
				"name": { "type": "text" },
				"description": { "type": "text" },
				"price": { "type": "double" },
				"category": { "type": "text" }
			}
		}
	}`

	createRes, err := e.client.Indices.Create(
		e.index,
		e.client.Indices.Create.WithBody(bytes.NewReader([]byte(mapping))),
		e.client.Indices.Create.WithContext(ctx),
	)
	if err != nil {
		return err
	}
	defer createRes.Body.Close()

	if createRes.IsError() {
		body, _ := io.ReadAll(createRes.Body)
		return fmt.Errorf("could not create elasticsearch index: %s", string(body))
	}

	return nil
}

func (e *ElasticsearchClient) IndexProduct(ctx context.Context, product models.Product) error {
	body, err := json.Marshal(product)
	if err != nil {
		return err
	}

	res, err := e.client.Index(
		e.index,
		bytes.NewReader(body),
		e.client.Index.WithDocumentID(fmt.Sprintf("%d", product.ID)),
		e.client.Index.WithContext(ctx),
		e.client.Index.WithRefresh("true"),
	)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.IsError() {
		body, _ := io.ReadAll(res.Body)
		return fmt.Errorf("could not index product: %s", string(body))
	}

	return nil
}

func (e *ElasticsearchClient) DeleteProduct(ctx context.Context, productID uint) error {
	res, err := e.client.Delete(
		e.index,
		fmt.Sprintf("%d", productID),
		e.client.Delete.WithContext(ctx),
		e.client.Delete.WithRefresh("true"),
	)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	return nil
}

func (e *ElasticsearchClient) SearchProducts(ctx context.Context, query string) ([]models.Product, error) {
	searchBody := map[string]interface{}{
		"query": map[string]interface{}{
			"multi_match": map[string]interface{}{
				"query":  query,
				"fields": []string{"name", "description", "category"},
			},
		},
	}

	body, err := json.Marshal(searchBody)
	if err != nil {
		return nil, err
	}

	res, err := e.client.Search(
		e.client.Search.WithContext(ctx),
		e.client.Search.WithIndex(e.index),
		e.client.Search.WithBody(bytes.NewReader(body)),
	)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.IsError() {
		responseBody, _ := io.ReadAll(res.Body)
		return nil, fmt.Errorf("elasticsearch search error: %s", string(responseBody))
	}

	var parsed struct {
		Hits struct {
			Hits []struct {
				Source models.Product `json:"_source"`
			} `json:"hits"`
		} `json:"hits"`
	}

	if err := json.NewDecoder(res.Body).Decode(&parsed); err != nil {
		return nil, err
	}

	products := make([]models.Product, 0, len(parsed.Hits.Hits))
	for _, hit := range parsed.Hits.Hits {
		products = append(products, hit.Source)
	}

	return products, nil
}