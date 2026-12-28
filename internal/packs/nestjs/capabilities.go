package nestjs

import "github.com/BrayanGuerreroXD/api-witness/internal/packs"

// Capabilities states what the pack reads (RD-7).
func (Pack) Capabilities() []packs.Capability {
	yes := func(name string) packs.Capability { return packs.Capability{Name: name, Support: packs.Supported} }
	partial := func(name, note string) packs.Capability {
		return packs.Capability{Name: name, Support: packs.Partial, Note: note}
	}
	no := func(name, note string) packs.Capability {
		return packs.Capability{Name: name, Support: packs.Unsupported, Note: note}
	}
	return []packs.Capability{
		yes("controllers and route decorators, with a literal global prefix, exclusions and URI versions"),
		yes("@Param, @Query, @Headers and @Body parameters, and the 400 of built-in parse pipes"),
		yes("DTO classes with class-validator, nested, inherited and generic types, enums"),
		yes("PartialType, PickType and OmitType"),
		yes("@HttpCode, built-in HTTP exceptions, exception filters and errorHttpStatusCode"),
		yes("ValidationPipe applied globally, to a controller, a route or a parameter"),
		yes("constructor injection of project providers, including tokens with useClass"),
		yes("prefixes read through ConfigService from registerAs and load factories, and Joi or class defaults"),
		partial("modules chosen by a condition", "what every branch registers is read"),
		partial("guards", "recorded by name; what they answer is not read"),
		partial("RouterModule", "literal registrations are read"),
		partial("custom validators", "recorded by name only"),
		no("dynamic modules", "reported as a gap; their literal controllers are listed"),
		no("mapped types other than PartialType, PickType and OmitType", "reported as a gap"),
		no("statuses computed at runtime", "reported as a gap"),
		no("prefixes and versions set dynamically", "reported as gaps"),
		no("interceptors and middleware", "a response mapped by an interceptor is reported as a gap"),
		no("microservice, GraphQL and WebSocket handlers", "not read"),
	}
}
