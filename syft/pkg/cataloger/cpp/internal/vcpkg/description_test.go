package vcpkg

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDescription_UnmarshalJSON(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    description
		wantErr require.ErrorAssertionFunc
	}{
		{name: "string", input: `"NetSSL support"`, want: description{"NetSSL support"}},
		{name: "array", input: `["NetSSL support", "Uses OpenSSL by default."]`, want: description{"NetSSL support", "Uses OpenSSL by default."}},
		{name: "invalid", input: `42`, wantErr: require.Error},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.wantErr == nil {
				tt.wantErr = require.NoError
			}
			var got description
			tt.wantErr(t, json.Unmarshal([]byte(tt.input), &got))
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestFeatureEntry_ArrayDescription(t *testing.T) {
	// shape of the poco port's "netssl" feature, which used to fail the whole manifest
	var v Vcpkg
	require.NoError(t, json.Unmarshal([]byte(`{"name":"poco","features":{"netssl":{"description":["a","b"]}}}`), &v))
	assert.Equal(t, description{"a", "b"}, v.Features["netssl"].Description)
}
