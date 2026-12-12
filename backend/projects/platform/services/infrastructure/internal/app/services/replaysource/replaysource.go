package replaysource

import "grovehub/services/infrastructure/internal/app/services/replaysource/operations/published"

type Source interface{ published.Operation }
