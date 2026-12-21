package config

import "testing"

func TestLoadJWTValidationSettings(t *testing.T) {
	t.Setenv("JWT_ISSUER", "")
	t.Setenv("JWT_AUDIENCE", "")

	for _, tt := range []struct {
		name    string
		flags   []string
		wantErr bool
	}{
		{name: "both absent"},
		{name: "both configured", flags: []string{"--jwt-issuer=issuer", "--jwt-audience=audience"}},
		{name: "issuer only", flags: []string{"--jwt-issuer=issuer"}, wantErr: true},
		{name: "audience only", flags: []string{"--jwt-audience=audience"}, wantErr: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			args := append([]string{"--backend-url=http://backend", "--teleport-cluster=teleport.example"}, tt.flags...)
			_, err := Load(args)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Load() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
