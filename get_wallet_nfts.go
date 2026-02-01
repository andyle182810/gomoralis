package gomoralis

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
)

var (
	ErrAddressRequired = errors.New("address is required")
	ErrMetadataEmpty   = errors.New("metadata is empty")
)

type GetWalletNFTsRequest struct {
	Address           string
	Chain             string
	Format            string
	Limit             int
	Cursor            string
	TokenAddresses    []string
	ExcludeSpam       bool
	NormalizeMetadata bool
	MediaItems        bool
	IncludePrices     bool
}

func (r *GetWalletNFTsRequest) toQuery() url.Values {
	query := url.Values{}

	if r.Chain != "" {
		query.Set("chain", r.Chain)
	}

	if r.Format != "" {
		query.Set("format", r.Format)
	}

	if r.Limit > 0 {
		query.Set("limit", strconv.Itoa(r.Limit))
	}

	if r.Cursor != "" {
		query.Set("cursor", r.Cursor)
	}

	for _, addr := range r.TokenAddresses {
		query.Add("token_addresses", addr)
	}

	if r.ExcludeSpam {
		query.Set("exclude_spam", "true")
	}

	if r.NormalizeMetadata {
		query.Set("normalizeMetadata", "true")
	}

	if r.MediaItems {
		query.Set("media_items", "true")
	}

	if r.IncludePrices {
		query.Set("include_prices", "true")
	}

	return query
}

type GetWalletNFTsResponse struct {
	Status   string `json:"status"`
	Page     int    `json:"page"`
	PageSize int    `json:"page_size"`
	Cursor   string `json:"cursor"`
	Result   []NFT  `json:"result"`
}

func (c *Client) GetWalletNFTs(ctx context.Context, req *GetWalletNFTsRequest) (*GetWalletNFTsResponse, error) {
	if req == nil || req.Address == "" {
		return nil, ErrAddressRequired
	}

	apiRequest := &request{
		Method:   http.MethodGet,
		Endpoint: fmt.Sprintf("/%s/nft", req.Address),
		Query:    req.toQuery(),
		Header:   nil,
		Body:     nil,
		FullURL:  "",
	}

	rawResponse, err := c.execute(ctx, apiRequest)
	if err != nil {
		return nil, err
	}

	response := new(GetWalletNFTsResponse)
	if err := json.Unmarshal(rawResponse, response); err != nil {
		return nil, err
	}

	return response, nil
}

type NFT struct {
	TokenAddress          string              `json:"token_address"`
	TokenID               string              `json:"token_id"`
	Amount                string              `json:"amount"`
	OwnerOf               string              `json:"owner_of"`
	TokenHash             string              `json:"token_hash"`
	BlockNumberMinted     *string             `json:"block_number_minted"`
	BlockNumber           string              `json:"block_number"`
	ContractType          string              `json:"contract_type"`
	Name                  string              `json:"name"`
	Symbol                string              `json:"symbol"`
	TokenURI              string              `json:"token_uri"`
	Metadata              string              `json:"metadata"`
	LastTokenURISync      string              `json:"last_token_uri_sync"`
	LastMetadataSync      string              `json:"last_metadata_sync"`
	MinterAddress         string              `json:"minter_address"`
	FloorPrice            *string             `json:"floor_price"`
	FloorPriceUSD         *string             `json:"floor_price_usd"`
	FloorPriceCurrency    *string             `json:"floor_price_currency"`
	RarityRank            *int                `json:"rarity_rank"`
	RarityPercentage      *float64            `json:"rarity_percentage"`
	RarityLabel           string              `json:"rarity_label"`
	VerifiedCollection    bool                `json:"verified_collection"`
	PossibleSpam          bool                `json:"possible_spam"`
	CollectionLogo        string              `json:"collection_logo"`
	CollectionBannerImage string              `json:"collection_banner_image"`
	CollectionCategory    string              `json:"collection_category"`
	ProjectURL            string              `json:"project_url"`
	WikiURL               string              `json:"wiki_url"`
	DiscordURL            string              `json:"discord_url"`
	TelegramURL           string              `json:"telegram_url"`
	TwitterUsername       *string             `json:"twitter_username"`
	InstagramUsername     string              `json:"instagram_username"`
	NormalizedMetadata    *NormalizedMetadata `json:"normalized_metadata"`
	ListPrice             *ListPrice          `json:"list_price"`
	Media                 *NFTMedia           `json:"media"`
}

type NormalizedMetadata struct {
	Name         string         `json:"name"`
	Description  string         `json:"description"`
	AnimationURL *string        `json:"animation_url"`
	ExternalLink *string        `json:"external_link"`
	ExternalURL  *string        `json:"external_url"`
	Image        string         `json:"image"`
	Attributes   []NFTAttribute `json:"attributes"`
}

type NFTAttribute struct {
	TraitType   string   `json:"trait_type"`
	Value       any      `json:"value"`
	DisplayType *string  `json:"display_type"`
	MaxValue    *float64 `json:"max_value"`
	TraitCount  int      `json:"trait_count"`
	Order       *int     `json:"order"`
	RarityLabel string   `json:"rarity_label"`
	Count       int      `json:"count"`
	Percentage  float64  `json:"percentage"`
}

type ListPrice struct {
	Listed        bool    `json:"listed"`
	Price         *string `json:"price"`
	PriceCurrency *string `json:"price_currency"`
	PriceUSD      *string `json:"price_usd"`
	Marketplace   *string `json:"marketplace"`
}

type NFTMedia struct {
	Status           string           `json:"status"`
	MimeType         string           `json:"mimetype"`
	ParentHash       string           `json:"parent_hash"`
	MediaCollection  *MediaCollection `json:"media_collection"`
	OriginalMediaURL string           `json:"original_media_url"`
}

type MediaCollection struct {
	Low    *MediaItem `json:"low"`
	Medium *MediaItem `json:"medium"`
	High   *MediaItem `json:"high"`
}

type MediaItem struct {
	Height int    `json:"height"`
	Width  int    `json:"width"`
	URL    string `json:"url"`
}

type ParsedMetadata struct {
	Name        string              `json:"name"`
	Description string              `json:"description"`
	Image       string              `json:"image"`
	Attributes  []MetadataAttribute `json:"attributes"`
}

type MetadataAttribute struct {
	TraitType string `json:"trait_type"`
	Value     any    `json:"value"`
}

func (a *MetadataAttribute) ValueString() string {
	if a.Value == nil {
		return ""
	}

	switch val := a.Value.(type) {
	case string:
		return val
	case float64:
		if val == float64(int64(val)) {
			return strconv.FormatInt(int64(val), 10)
		}

		return strconv.FormatFloat(val, 'f', -1, 64)
	case int:
		return strconv.Itoa(val)
	case int64:
		return strconv.FormatInt(val, 10)
	case bool:
		return strconv.FormatBool(val)
	default:
		return fmt.Sprintf("%v", val)
	}
}

func (n *NFT) ParseMetadata() (*ParsedMetadata, error) {
	if n.Metadata == "" {
		return nil, ErrMetadataEmpty
	}

	var parsed ParsedMetadata
	if err := json.Unmarshal([]byte(n.Metadata), &parsed); err != nil {
		return nil, fmt.Errorf("failed to parse metadata: %w", err)
	}

	return &parsed, nil
}

const defaultStreamBatchSize = 100

func (c *Client) StreamWalletNFTs(ctx context.Context, address, chain string) (<-chan []NFT, <-chan error) {
	nftCh := make(chan []NFT, 1)
	errCh := make(chan error, 1)

	go func() {
		defer close(nftCh)
		defer close(errCh)

		var cursor string

		for {
			req := &GetWalletNFTsRequest{
				Address:           address,
				Chain:             chain,
				Format:            "decimal",
				Limit:             defaultStreamBatchSize,
				Cursor:            cursor,
				TokenAddresses:    nil,
				ExcludeSpam:       false,
				NormalizeMetadata: false,
				MediaItems:        true,
				IncludePrices:     false,
			}

			resp, err := c.GetWalletNFTs(ctx, req)
			if err != nil {
				errCh <- err

				return
			}

			if len(resp.Result) == 0 {
				return
			}

			select {
			case nftCh <- resp.Result:
			case <-ctx.Done():
				errCh <- ctx.Err()

				return
			}

			if resp.Cursor == "" {
				return
			}

			cursor = resp.Cursor
		}
	}()

	return nftCh, errCh
}
