package replaysource

import client "grovehub/services/infrastructure/client/messaging"

type Source interface{ client.ReplaySource }
