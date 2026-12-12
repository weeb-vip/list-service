package directives

import "github.com/weeb-vip/list-service/graph/generated"

func GetDirectives() generated.DirectiveRoot {
	return generated.DirectiveRoot{HasRole: HasRole}
}
