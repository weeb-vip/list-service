package middleware

import "testing"

func TestOperationNames(t *testing.T) {
	tests := []struct {
		name          string
		in            string
		wantOperation string
		wantFetch     string
	}{
		{"router subgraph fetch", "CharactersAndStaffByAnimeId__anime_api__0", "CharactersAndStaffByAnimeId", "CharactersAndStaffByAnimeId__anime_api__0"},
		{"multi-digit fetch id", "getAnimeDetailsBySlug__anime_api__12", "getAnimeDetailsBySlug", "getAnimeDetailsBySlug__anime_api__12"},
		{"operation name containing double underscore", "get__thing__anime_api__1", "get__thing", "get__thing__anime_api__1"},
		{"plain client name, no router", "getAnimeDetailsBySlug", "getAnimeDetailsBySlug", ""},
		{"anonymous", "", "", ""},
		{"non-numeric fetch id is left alone", "a__b__c", "a__b__c", ""},
		{"empty subgraph is left alone", "Op____0", "Op____0", ""},
		{"empty operation is left alone", "__anime_api__0", "__anime_api__0", ""},
		{"only two parts", "Op__anime_api", "Op__anime_api", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotOperation, gotFetch := operationNames(tt.in)
			if gotOperation != tt.wantOperation || gotFetch != tt.wantFetch {
				t.Fatalf("operationNames(%q) = (%q, %q), want (%q, %q)", tt.in, gotOperation, gotFetch, tt.wantOperation, tt.wantFetch)
			}
		})
	}
}
