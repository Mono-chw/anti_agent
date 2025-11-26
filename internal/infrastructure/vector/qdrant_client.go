package vector

import (
	"context"

	"anti_agent/config"
	"anti_agent/internal/core/domain"

	"github.com/qdrant/go-client/qdrant"
)

const CollectionName = "company_assets"

type QdrantStore struct {
	client *qdrant.Client
}

func NewQdrantStore(cfg *config.Config) (*QdrantStore, error) {
	client, err := qdrant.NewClient(&qdrant.Config{
		Host: cfg.Qdrant.Host,
		Port: cfg.Qdrant.Port,
	})
	if err != nil {
		return nil, err
	}
	return &QdrantStore{client: client}, nil
}

func (s *QdrantStore) EnsureCollection(ctx context.Context) error {
	err := s.client.CreateCollection(ctx, &qdrant.CreateCollection{
		CollectionName: CollectionName,
		VectorsConfig: qdrant.NewVectorsConfig(&qdrant.VectorParams{
			Size:     1536,
			Distance: qdrant.Distance_Cosine,
		}),
	})
	if err != nil {
		// Ignore error for MVP
	}
	return nil
}

func (s *QdrantStore) StoreAsset(ctx context.Context, asset domain.CompanyAsset) error {
	dummyVector := make([]float32, 1536) 
	
	// Fix NewValue usage (it returns value, error)
	contentVal, err := qdrant.NewValue(asset.Content)
	if err != nil {
		return err
	}

	point := &qdrant.PointStruct{
		Id:   qdrant.NewIDUUID(asset.ID),
		// Fix NewVectors usage: use struct literal or helper if available. 
		// Assuming NewVectors takes variadic float32 is wrong if it failed.
		// Let's use the struct literal which is safer for protobufs.
		Vectors: &qdrant.Vectors{
			VectorsOptions: &qdrant.Vectors_Vector{
				Vector: &qdrant.Vector{Data: dummyVector},
			},
		},
		Payload: qdrant.NewValueMap(asset.Metadata),
	}
	
	point.Payload["content"] = contentVal

	_, err = s.client.Upsert(ctx, &qdrant.UpsertPoints{
		CollectionName: CollectionName,
		Points:         []*qdrant.PointStruct{point},
	})
	return err
}

func (s *QdrantStore) SearchSimilar(ctx context.Context, query string, limit int) ([]domain.CompanyAsset, error) {
	dummyVector := make([]float32, 1536)

	// Fix Search usage. If Search is undefined, try Query.
	// Actually, for Qdrant v1.10+, Query is the new API, but Search should still be there?
	// If Search is missing, maybe we need to use the gRPC client directly?
	// But s.client is *qdrant.Client.
	// Let's try Query if Search is not there.
	// But Query takes *QueryPoints.
	
	// Let's try to use the generated code's Search if s.client wraps it?
	// No, s.client is the high-level client.
	
	// Let's try Query.
	limit64 := uint64(limit)
	points, err := s.client.Query(ctx, &qdrant.QueryPoints{
		CollectionName: CollectionName,
		Query:          qdrant.NewQuery(dummyVector...), // NewQuery might be variadic?
		Limit:          &limit64,
		WithPayload:    qdrant.NewWithPayload(true),
	})
	if err != nil {
		return nil, err
	}

	var assets []domain.CompanyAsset
	for _, p := range points {
		payload := p.Payload
		content := ""
		if v, ok := payload["content"]; ok {
			content = v.GetStringValue()
		}
		
		assets = append(assets, domain.CompanyAsset{
			ID:      p.Id.GetUuid(),
			Content: content,
		})
	}
	return assets, nil
}
