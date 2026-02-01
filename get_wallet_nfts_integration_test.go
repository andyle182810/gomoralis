package gomoralis_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/andyle182810/gomoralis"
)

func TestIntegration_GetWalletNFTs_ValidAddress(t *testing.T) {
	t.Parallel()

	client := newTestClient(t)

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	req := &gomoralis.GetWalletNFTsRequest{
		Address:           "0xceb39b8c91c600f5fdba4c95d0966efa7aab297d",
		Chain:             "avalanche",
		Format:            "",
		Limit:             1,
		Cursor:            "",
		TokenAddresses:    nil,
		ExcludeSpam:       false,
		NormalizeMetadata: false,
		MediaItems:        false,
		IncludePrices:     false,
	}

	resp, err := client.GetWalletNFTs(ctx, req)
	if err != nil {
		t.Fatalf("GetWalletNFTs returned error: %v", err)
	}

	if resp == nil {
		t.Fatal("response is nil")
	}

	t.Logf("NFTs retrieved successfully")
	t.Logf("  Status: %s", resp.Status)
	t.Logf("  Page: %d", resp.Page)
	t.Logf("  PageSize: %d", resp.PageSize)
	t.Logf("  Cursor: %s", resp.Cursor)
	t.Logf("  Result count: %d", len(resp.Result))

	if len(resp.Result) > 0 {
		nft := resp.Result[0]

		t.Logf("  First NFT:")
		t.Logf("    Token Address: %s", nft.TokenAddress)
		t.Logf("    Token ID: %s", nft.TokenID)
		t.Logf("    Name: %s", nft.Name)
		t.Logf("    Contract Type: %s", nft.ContractType)
	}
}

func TestIntegration_GetWalletNFTs_NonExistentAddress(t *testing.T) {
	t.Parallel()

	client := newTestClient(t)

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	req := &gomoralis.GetWalletNFTsRequest{
		Address:           "0x0000000000000000000000000000000000000001",
		Chain:             "eth",
		Format:            "",
		Limit:             0,
		Cursor:            "",
		TokenAddresses:    nil,
		ExcludeSpam:       false,
		NormalizeMetadata: false,
		MediaItems:        false,
		IncludePrices:     false,
	}

	resp, err := client.GetWalletNFTs(ctx, req)
	if err != nil {
		t.Logf("GetWalletNFTs returned error (may be expected): %v", err)

		return
	}

	if len(resp.Result) == 0 {
		t.Logf("API correctly returned empty result for address with no NFTs")
	} else {
		t.Logf("API returned %d NFTs for the address", len(resp.Result))
	}
}

func TestIntegration_GetWalletNFTs_InvalidAddressFormat(t *testing.T) {
	t.Parallel()

	client := newTestClient(t)

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	req := &gomoralis.GetWalletNFTsRequest{
		Address:           "invalid-address-format",
		Chain:             "eth",
		Format:            "",
		Limit:             0,
		Cursor:            "",
		TokenAddresses:    nil,
		ExcludeSpam:       false,
		NormalizeMetadata: false,
		MediaItems:        false,
		IncludePrices:     false,
	}

	resp, err := client.GetWalletNFTs(ctx, req)
	if err != nil {
		t.Logf("GetWalletNFTs returned error for invalid address: %v", err)

		return
	}

	t.Logf("Response status: %s, result count: %d", resp.Status, len(resp.Result))
}

func TestIntegration_GetWalletNFTs_EmptyAddress(t *testing.T) {
	t.Parallel()

	client := newTestClient(t)

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	req := &gomoralis.GetWalletNFTsRequest{
		Address:           "",
		Chain:             "eth",
		Format:            "",
		Limit:             0,
		Cursor:            "",
		TokenAddresses:    nil,
		ExcludeSpam:       false,
		NormalizeMetadata: false,
		MediaItems:        false,
		IncludePrices:     false,
	}

	_, err := client.GetWalletNFTs(ctx, req)
	if err == nil {
		t.Error("expected error for empty address, got nil")
	} else {
		t.Logf("Correctly returned error for empty address: %v", err)
	}
}

func TestIntegration_GetWalletNFTs_NilRequest(t *testing.T) {
	t.Parallel()

	client := newTestClient(t)

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	_, err := client.GetWalletNFTs(ctx, nil)
	if err == nil {
		t.Error("expected error for nil request, got nil")
	} else {
		t.Logf("Correctly returned error for nil request: %v", err)
	}
}

func TestIntegration_GetWalletNFTs_DifferentChains(t *testing.T) {
	t.Parallel()

	client := newTestClient(t)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)

	chains := []string{
		"eth",
		"avalanche",
	}

	for _, chain := range chains {
		t.Run(chain, func(t *testing.T) {
			t.Parallel()

			req := &gomoralis.GetWalletNFTsRequest{
				Address:           "0xceb39b8c91c600f5fdba4c95d0966efa7aab297d",
				Chain:             chain,
				Format:            "",
				Limit:             5,
				Cursor:            "",
				TokenAddresses:    nil,
				ExcludeSpam:       false,
				NormalizeMetadata: false,
				MediaItems:        false,
				IncludePrices:     false,
			}

			resp, err := client.GetWalletNFTs(ctx, req)
			if err != nil {
				t.Logf("GetWalletNFTs returned error for chain %s: %v", chain, err)

				return
			}

			t.Logf("Response for %s: result_count=%d", chain, len(resp.Result))
		})
	}
}

func TestIntegration_GetWalletNFTs_ContextTimeout(t *testing.T) {
	t.Parallel()

	client := newTestClient(t)

	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Millisecond)
	defer cancel()

	req := &gomoralis.GetWalletNFTsRequest{
		Address:           "0xd8da6bf26964af9d7eed9e03e53415d37aa96045",
		Chain:             "eth",
		Format:            "",
		Limit:             0,
		Cursor:            "",
		TokenAddresses:    nil,
		ExcludeSpam:       false,
		NormalizeMetadata: false,
		MediaItems:        false,
		IncludePrices:     false,
	}

	_, err := client.GetWalletNFTs(ctx, req)
	if err == nil {
		t.Log("Request completed before timeout (fast network)")
	} else {
		if strings.Contains(err.Error(), "context") ||
			strings.Contains(err.Error(), "deadline") ||
			strings.Contains(err.Error(), "timeout") {
			t.Logf("Context timeout error as expected: %v", err)
		} else {
			t.Logf("Got error (may or may not be timeout related): %v", err)
		}
	}
}

func TestIntegration_GetWalletNFTs_ContextCancellation(t *testing.T) {
	t.Parallel()

	client := newTestClient(t)

	ctx, cancel := context.WithCancel(context.Background())

	req := &gomoralis.GetWalletNFTsRequest{
		Address:           "0xceb39b8c91c600f5fdba4c95d0966efa7aab297d",
		Chain:             "eth",
		Format:            "",
		Limit:             0,
		Cursor:            "",
		TokenAddresses:    nil,
		ExcludeSpam:       false,
		NormalizeMetadata: false,
		MediaItems:        false,
		IncludePrices:     false,
	}

	cancel()

	_, err := client.GetWalletNFTs(ctx, req)
	if err == nil {
		t.Error("expected error for cancelled context, got nil")
	} else {
		t.Logf("Context cancellation error as expected: %v", err)
	}
}

func TestIntegration_GetWalletNFTs_WithAllOptions(t *testing.T) {
	t.Parallel()

	client := newTestClient(t)

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	req := &gomoralis.GetWalletNFTsRequest{
		Address:           "0xceb39b8c91c600f5fdba4c95d0966efa7aab297d",
		Chain:             "eth",
		Format:            "decimal",
		Limit:             5,
		Cursor:            "",
		TokenAddresses:    nil,
		ExcludeSpam:       true,
		NormalizeMetadata: true,
		MediaItems:        true,
		IncludePrices:     true,
	}

	resp, err := client.GetWalletNFTs(ctx, req)
	if err != nil {
		t.Fatalf("GetWalletNFTs returned error: %v", err)
	}

	t.Logf("Response with all options:")
	t.Logf("  Status: %s", resp.Status)
	t.Logf("  Result count: %d", len(resp.Result))

	for i, nft := range resp.Result {
		if i >= 3 {
			break
		}

		t.Logf("  NFT %d:", i+1)
		t.Logf("    Name: %s", nft.Name)
		t.Logf("    PossibleSpam: %v", nft.PossibleSpam)
		t.Logf("    FloorPrice: %v %v", nft.FloorPrice, nft.FloorPriceCurrency)

		if nft.Media != nil {
			t.Logf("    Media Status: %s", nft.Media.Status)
		}
	}
}

func TestIntegration_GetWalletNFTs_Pagination(t *testing.T) {
	t.Parallel()

	client := newTestClient(t)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	req := &gomoralis.GetWalletNFTsRequest{
		Address:           "0xceb39b8c91c600f5fdba4c95d0966efa7aab297d",
		Chain:             "eth",
		Format:            "",
		Limit:             5,
		Cursor:            "",
		TokenAddresses:    nil,
		ExcludeSpam:       false,
		NormalizeMetadata: false,
		MediaItems:        false,
		IncludePrices:     false,
	}

	resp, err := client.GetWalletNFTs(ctx, req)
	if err != nil {
		t.Fatalf("GetWalletNFTs returned error: %v", err)
	}

	t.Logf("First page: %d results, cursor: %s", len(resp.Result), resp.Cursor)

	if resp.Cursor == "" {
		t.Log("No cursor returned, only one page of results")

		return
	}

	req.Cursor = resp.Cursor

	resp2, err := client.GetWalletNFTs(ctx, req)
	if err != nil {
		t.Fatalf("GetWalletNFTs (page 2) returned error: %v", err)
	}

	t.Logf("Second page: %d results, cursor: %s", len(resp2.Result), resp2.Cursor)
}

func TestIntegration_GetWalletNFTs_LongTimeout(t *testing.T) {
	t.Parallel()

	client := newTestClient(t)

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	req := &gomoralis.GetWalletNFTsRequest{
		Address:           "0xceb39b8c91c600f5fdba4c95d0966efa7aab297d",
		Chain:             "eth",
		Format:            "",
		Limit:             10,
		Cursor:            "",
		TokenAddresses:    nil,
		ExcludeSpam:       false,
		NormalizeMetadata: false,
		MediaItems:        false,
		IncludePrices:     false,
	}

	start := time.Now()
	resp, err := client.GetWalletNFTs(ctx, req)
	duration := time.Since(start)

	if err != nil {
		t.Fatalf("GetWalletNFTs returned error: %v", err)
	}

	t.Logf("Request completed in %v", duration)
	t.Logf("Response: status=%s, result_count=%d", resp.Status, len(resp.Result))
}

func TestIntegration_GetWalletNFTs_ResponseDataFields(t *testing.T) {
	t.Parallel()

	client := newTestClient(t)

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	req := &gomoralis.GetWalletNFTsRequest{
		Address:           "0xceb39b8c91c600f5fdba4c95d0966efa7aab297d",
		Chain:             "eth",
		Format:            "",
		Limit:             1,
		Cursor:            "",
		TokenAddresses:    nil,
		ExcludeSpam:       false,
		NormalizeMetadata: false,
		MediaItems:        true,
		IncludePrices:     true,
	}

	resp, err := client.GetWalletNFTs(ctx, req)
	if err != nil {
		t.Fatalf("GetWalletNFTs returned error: %v", err)
	}

	if len(resp.Result) == 0 {
		t.Skip("No NFTs returned, skipping field validation")
	}

	nft := resp.Result[0]

	t.Logf("Response Data Fields:")
	t.Logf("  TokenAddress: %q", nft.TokenAddress)
	t.Logf("  TokenID: %q", nft.TokenID)
	t.Logf("  Amount: %q", nft.Amount)
	t.Logf("  OwnerOf: %q", nft.OwnerOf)
	t.Logf("  TokenHash: %q", nft.TokenHash)
	t.Logf("  BlockNumberMinted: %v", nft.BlockNumberMinted)
	t.Logf("  BlockNumber: %q", nft.BlockNumber)
	t.Logf("  ContractType: %q", nft.ContractType)
	t.Logf("  Name: %q", nft.Name)
	t.Logf("  Symbol: %q", nft.Symbol)
	t.Logf("  TokenURI: %q", nft.TokenURI)
	t.Logf("  Metadata length: %d", len(nft.Metadata))
	t.Logf("  LastTokenURISync: %q", nft.LastTokenURISync)
	t.Logf("  LastMetadataSync: %q", nft.LastMetadataSync)
	t.Logf("  MinterAddress: %q", nft.MinterAddress)
	t.Logf("  FloorPrice: %v", nft.FloorPrice)
	t.Logf("  FloorPriceUSD: %v", nft.FloorPriceUSD)
	t.Logf("  FloorPriceCurrency: %v", nft.FloorPriceCurrency)
	t.Logf("  RarityRank: %v", nft.RarityRank)
	t.Logf("  RarityPercentage: %v", nft.RarityPercentage)
	t.Logf("  RarityLabel: %q", nft.RarityLabel)
	t.Logf("  VerifiedCollection: %v", nft.VerifiedCollection)
	t.Logf("  PossibleSpam: %v", nft.PossibleSpam)
	t.Logf("  CollectionLogo: %q", nft.CollectionLogo)
	t.Logf("  CollectionBannerImage: %q", nft.CollectionBannerImage)

	if nft.Media != nil {
		t.Logf("  Media.Status: %q", nft.Media.Status)
		t.Logf("  Media.MimeType: %q", nft.Media.MimeType)
		t.Logf("  Media.OriginalMediaURL: %q", nft.Media.OriginalMediaURL)
	}

	if nft.TokenAddress == "" {
		t.Error("TokenAddress should not be empty")
	}

	if nft.TokenID == "" {
		t.Error("TokenID should not be empty")
	}
}

func TestIntegration_GetWalletNFTs_ConcurrentRequests(t *testing.T) {
	t.Parallel()

	client := newTestClient(t)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	addresses := []string{
		"0xceb39b8c91c600f5fdba4c95d0966efa7aab297d",
		"0xab5801a7d398351b8be11c439e05c5b3259aec9b",
	}

	results := make(chan struct {
		address     string
		resultCount int
		err         error
	}, len(addresses))

	for _, address := range addresses {
		go func() {
			req := &gomoralis.GetWalletNFTsRequest{
				Address:           address,
				Chain:             "eth",
				Format:            "",
				Limit:             5,
				Cursor:            "",
				TokenAddresses:    nil,
				ExcludeSpam:       false,
				NormalizeMetadata: false,
				MediaItems:        false,
				IncludePrices:     false,
			}

			resp, err := client.GetWalletNFTs(ctx, req)

			result := struct {
				address     string
				resultCount int
				err         error
			}{
				address:     address,
				resultCount: 0,
				err:         err,
			}

			if err == nil && resp != nil {
				result.resultCount = len(resp.Result)
			}

			results <- result
		}()
	}

	for range addresses {
		result := <-results
		if result.err != nil {
			t.Logf("Concurrent request for %s failed: %v", result.address, result.err)
		} else {
			t.Logf("Concurrent request for %s: result_count=%d", result.address, result.resultCount)
		}
	}
}

func TestIntegration_GetWalletNFTs_RepeatedRequests(t *testing.T) {
	t.Parallel()

	client := newTestClient(t)

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	req := &gomoralis.GetWalletNFTsRequest{
		Address:           "0xceb39b8c91c600f5fdba4c95d0966efa7aab297d",
		Chain:             "eth",
		Format:            "",
		Limit:             5,
		Cursor:            "",
		TokenAddresses:    nil,
		ExcludeSpam:       false,
		NormalizeMetadata: false,
		MediaItems:        false,
		IncludePrices:     false,
	}

	for requestNum := range 3 {
		resp, err := client.GetWalletNFTs(ctx, req)
		if err != nil {
			t.Errorf("Request %d failed: %v", requestNum+1, err)

			continue
		}

		t.Logf("Request %d: status=%s, result_count=%d", requestNum+1, resp.Status, len(resp.Result))
	}
}

func TestIntegration_GetWalletNFTs_TokenAddressesFilter(t *testing.T) {
	t.Parallel()

	client := newTestClient(t)

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	req := &gomoralis.GetWalletNFTsRequest{
		Address: "0xceb39b8c91c600f5fdba4c95d0966efa7aab297d",
		Chain:   "eth",
		Format:  "",
		Limit:   10,
		Cursor:  "",
		TokenAddresses: []string{
			"0xbc4ca0eda7647a8ab7c2061c2e118a18a936f13d", // BAYC
		},
		ExcludeSpam:       false,
		NormalizeMetadata: false,
		MediaItems:        false,
		IncludePrices:     false,
	}

	resp, err := client.GetWalletNFTs(ctx, req)
	if err != nil {
		t.Logf("GetWalletNFTs returned error: %v", err)

		return
	}

	t.Logf("Filtered by token address: result_count=%d", len(resp.Result))

	for i, nft := range resp.Result {
		t.Logf("  NFT %d: %s - %s", i+1, nft.Name, nft.TokenAddress)
	}
}

func TestIntegration_StreamWalletNFTs_ValidAddress(t *testing.T) {
	t.Parallel()

	client := newTestClient(t)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	nftCh, errCh := client.StreamWalletNFTs(ctx, "0xceb39b8c91c600f5fdba4c95d0966efa7aab297d", "avalanche")

	totalNFTs := 0
	batchCount := 0

	for {
		select {
		case nfts, ok := <-nftCh:
			if !ok {
				t.Logf("Stream completed: %d batches, %d total NFTs", batchCount, totalNFTs)

				return
			}

			batchCount++
			totalNFTs += len(nfts)
			t.Logf("Batch %d: received %d NFTs", batchCount, len(nfts))

			if batchCount == 1 && len(nfts) > 0 {
				nft := nfts[0]
				t.Logf("  First NFT: %s (ID: %s)", nft.Name, nft.TokenID)
			}

		case err := <-errCh:
			if err != nil {
				t.Fatalf("StreamWalletNFTs returned error: %v", err)
			}

			return
		}
	}
}

func TestIntegration_StreamWalletNFTs_EmptyAddress(t *testing.T) {
	t.Parallel()

	client := newTestClient(t)

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	nftCh, errCh := client.StreamWalletNFTs(ctx, "", "eth")

	select {
	case <-nftCh:
		t.Error("expected error for empty address, got NFT batch")
	case err := <-errCh:
		if err == nil {
			t.Error("expected error for empty address, got nil")
		} else {
			t.Logf("Correctly returned error for empty address: %v", err)
		}
	case <-ctx.Done():
		t.Error("context timed out waiting for error")
	}
}

func TestIntegration_StreamWalletNFTs_InvalidAddress(t *testing.T) {
	t.Parallel()

	client := newTestClient(t)

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	nftCh, errCh := client.StreamWalletNFTs(ctx, "invalid-address", "eth")

	for {
		select {
		case _, ok := <-nftCh:
			if !ok {
				t.Log("Stream closed for invalid address")

				return
			}
		case err := <-errCh:
			if err != nil {
				t.Logf("Received error for invalid address: %v", err)
			}

			return
		case <-ctx.Done():
			t.Log("Context done")

			return
		}
	}
}

func TestIntegration_StreamWalletNFTs_ContextCancellation(t *testing.T) {
	t.Parallel()

	client := newTestClient(t)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	nftCh, errCh := client.StreamWalletNFTs(ctx, "0xceb39b8c91c600f5fdba4c95d0966efa7aab297d", "eth")

	select {
	case <-nftCh:
	case err := <-errCh:
		if err != nil {
			t.Logf("Context cancellation error as expected: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Error("timeout waiting for cancellation response")
	}
}

func TestIntegration_StreamWalletNFTs_ContextTimeout(t *testing.T) {
	t.Parallel()

	client := newTestClient(t)

	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Millisecond)
	defer cancel()

	nftCh, errCh := client.StreamWalletNFTs(ctx, "0xceb39b8c91c600f5fdba4c95d0966efa7aab297d", "eth")

	select {
	case <-nftCh:
		t.Log("Request completed before timeout (fast network)")
	case err := <-errCh:
		if err != nil {
			if strings.Contains(err.Error(), "context") ||
				strings.Contains(err.Error(), "deadline") ||
				strings.Contains(err.Error(), "timeout") {
				t.Logf("Context timeout error as expected: %v", err)
			} else {
				t.Logf("Got error (may or may not be timeout related): %v", err)
			}
		}
	case <-time.After(5 * time.Second):
		t.Error("test timeout waiting for response")
	}
}

func TestIntegration_StreamWalletNFTs_DifferentChains(t *testing.T) {
	t.Parallel()

	client := newTestClient(t)

	chains := []string{"eth", "avalanche"}

	for _, chain := range chains {
		t.Run(chain, func(t *testing.T) {
			t.Parallel()

			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()

			nftCh, errCh := client.StreamWalletNFTs(ctx, "0xceb39b8c91c600f5fdba4c95d0966efa7aab297d", chain)

			totalNFTs := 0

			for {
				select {
				case nfts, ok := <-nftCh:
					if !ok {
						t.Logf("Chain %s: streamed %d total NFTs", chain, totalNFTs)

						return
					}

					totalNFTs += len(nfts)

				case err := <-errCh:
					if err != nil {
						t.Logf("Chain %s returned error: %v", chain, err)
					}

					return
				}
			}
		})
	}
}

func TestIntegration_StreamWalletNFTs_NonExistentAddress(t *testing.T) {
	t.Parallel()

	client := newTestClient(t)

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	nftCh, errCh := client.StreamWalletNFTs(ctx, "0x0000000000000000000000000000000000000001", "eth")

	for {
		select {
		case nfts, ok := <-nftCh:
			if !ok {
				t.Log("Stream closed for address with no NFTs")

				return
			}

			if len(nfts) == 0 {
				t.Log("Received empty batch")
			} else {
				t.Logf("Received %d NFTs (unexpected for this address)", len(nfts))
			}

		case err := <-errCh:
			if err != nil {
				t.Logf("Error for non-existent address: %v", err)
			}

			return
		}
	}
}

func TestIntegration_StreamWalletNFTs_ConcurrentStreams(t *testing.T) {
	t.Parallel()

	client := newTestClient(t)

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	addresses := []string{
		"0xceb39b8c91c600f5fdba4c95d0966efa7aab297d",
		"0xab5801a7d398351b8be11c439e05c5b3259aec9b",
	}

	type streamResult struct {
		address    string
		nftCount   int
		batchCount int
		err        error
	}

	results := make(chan streamResult, len(addresses))

	for _, addr := range addresses {
		go func() {
			nftCh, errCh := client.StreamWalletNFTs(ctx, addr, "eth")

			result := streamResult{
				address:    addr,
				nftCount:   0,
				batchCount: 0,
				err:        nil,
			}

			for {
				select {
				case nfts, ok := <-nftCh:
					if !ok {
						results <- result

						return
					}

					result.batchCount++
					result.nftCount += len(nfts)

				case err := <-errCh:
					result.err = err
					results <- result

					return
				}
			}
		}()
	}

	for range addresses {
		result := <-results
		if result.err != nil {
			t.Logf("Stream for %s failed: %v", result.address, result.err)
		} else {
			t.Logf("Stream for %s: %d batches, %d NFTs", result.address, result.batchCount, result.nftCount)
		}
	}
}

func TestIntegration_StreamWalletNFTs_ChannelsClosed(t *testing.T) {
	t.Parallel()

	client := newTestClient(t)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	nftCh, errCh := client.StreamWalletNFTs(ctx, "0xceb39b8c91c600f5fdba4c95d0966efa7aab297d", "avalanche")

	batchCount := 0
	for nfts := range nftCh {
		batchCount++
		t.Logf("Consumed batch %d with %d NFTs", batchCount, len(nfts))
	}

	_, ok := <-nftCh
	if ok {
		t.Error("NFT channel should be closed")
	}

	select {
	case err, ok := <-errCh:
		if ok && err != nil {
			t.Logf("Error channel had error: %v", err)
		} else {
			t.Log("Error channel closed without error")
		}
	default:
		t.Log("Error channel empty (no error)")
	}
}
