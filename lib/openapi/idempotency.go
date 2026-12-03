package openapi

// IdempotencyKeyDescription is the text of the Idempotency-Key header in the
// description of every POST that takes it.
const IdempotencyKeyDescription = "Optional. The same key with the same body replays the stored answer (marked Idempotency-Replayed: true) for 24 hours; the same key with another body is 409, and so is a key whose first request is still in progress after a short wait. A key is scoped to the caller and the path. The answer is kept by the database together with the action that made it, so a replay is found on any instance and after a restart; a request that fails stores nothing and its retry runs again."
