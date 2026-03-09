package dictionary

import (
	"context"
	"fmt"

	"github.com/krezefal/eng-tg-bot/internal/transport/telegram"
)

type DictionaryUsecase struct {
	userRepo telegram.ActiveDictionaryUsecase
}

func NewDictionaryUsecase(userRepo telegram.ActiveDictionaryUsecase) *DictionaryUsecase {
	return &DictionaryUsecase{
		userRepo: userRepo,
	}
}

func (u *DictionaryUsecase) ActiveDictionaryID(ctx context.Context, userID int64) (string, error) {
	const op = "ActiveDictionaryID"

	dictionaryID, err := u.userRepo.GetActiveDictionaryID(ctx, userID)
	if err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}

	return dictionaryID, nil
}
