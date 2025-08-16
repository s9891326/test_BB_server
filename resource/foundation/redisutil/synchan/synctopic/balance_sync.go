package synctopic

import (
	"foundation/general"
	platform_proto "proto/platform/go"
)

type BalanceMessage struct {
	MemberId general.MemberId
	Balance  *platform_proto.CurrencyWallet
}

func BalanceToWallet(balances []general.PlatformMemberBalance) *platform_proto.CurrencyWallet {
	wallet := &platform_proto.CurrencyWallet{
		CurrencyWallet: map[string]string{},
	}
	for _, v := range balances {
		wallet.CurrencyWallet[v.Currency] = v.Balance.String()
	}
	return wallet
}
