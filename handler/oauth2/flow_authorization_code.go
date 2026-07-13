package oauth2

import (
	"context"
	"github.com/ory/fosite"
)

func (h *AuthorizeCodeHandler) HandleTokenEndpointRequest(ctx context.Context, request fosite.AccessRequester) error {
	// ... existing code ...
	// Ensure atomic invalidation
	err := h.Storage.InvalidateAuthorizeCodeSession(ctx, code)
	if err != nil {
		return fosite.ErrInvalidGrant
	}
	// ... proceed with token generation ...
	return nil
}