// seon/internal/categorize/categorize_test.go
package categorize

import "testing"

func TestCategorize(t *testing.T) {
	tests := []struct {
		filePath string
		nodeType string
		want     string
	}{
		// Route nodes
		{"app/page.tsx", "route", "routes"},
		{"app/dashboard/page.tsx", "route", "routes"},

		// Layout files
		{"app/layout.tsx", "file", "layouts"},
		{"app/loading.tsx", "file", "layouts"},
		{"app/error.tsx", "file", "layouts"},
		{"app/template.tsx", "file", "layouts"},
		{"app/not-found.tsx", "file", "layouts"},

		// Components directory
		{"src/components/Button.tsx", "file", "components"},
		{"components/ui/Card.tsx", "file", "components"},

		// Hooks directory
		{"src/hooks/useAuth.ts", "file", "hooks"},

		// Hook in lib/ directory — directory wins
		{"src/lib/useDebounce.ts", "file", "lib"},
		// Hook file outside any known directory — name pattern wins
		{"src/useLocalStorage.ts", "file", "hooks"},

		// API directory
		{"app/api/users/route.ts", "file", "api"},

		// Lib/utils
		{"src/lib/utils.ts", "file", "lib"},
		{"src/utils/format.ts", "file", "lib"},

		// State management
		{"src/store/useStore.ts", "file", "state"},
		{"src/context/AuthContext.tsx", "file", "state"},

		// Services
		{"src/services/api.ts", "file", "services"},

		// Database
		{"prisma/schema.prisma", "file", "database"},
		{"src/db/client.ts", "file", "database"},

		// Types
		{"src/types/index.ts", "file", "types"},

		// Config file name pattern
		{"src/app/next.config.mjs", "file", "config"},

		// Tests
		{"src/__tests__/Button.test.tsx", "file", "tests"},
		{"src/components/Button.test.tsx", "file", "tests"},
		{"src/components/Button.spec.tsx", "file", "tests"},

		// Styles
		{"src/styles/global.css", "file", "styles"},
		{"src/app/page.module.css", "file", "styles"},

		// Middleware
		{"src/middleware/auth.ts", "file", "middleware"},
		{"middleware.ts", "file", "middleware"},

		// Declaration files
		{"src/env.d.ts", "file", "types"},

		// Fallback
		{"src/app/page.tsx", "file", "other"},
		{"src/index.ts", "file", "other"},
	}

	for _, tt := range tests {
		t.Run(tt.filePath, func(t *testing.T) {
			got := Categorize(tt.filePath, tt.nodeType)
			if got != tt.want {
				t.Errorf("Categorize(%q, %q) = %q, want %q", tt.filePath, tt.nodeType, got, tt.want)
			}
		})
	}
}
