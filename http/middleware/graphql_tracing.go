package middleware

import (
	"context"
	"strings"

	"github.com/99designs/gqlgen/graphql"
	"github.com/weeb-vip/list-service/internal/logger"
	"github.com/weeb-vip/list-service/tracing"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

// GraphQLTracingExtension provides OpenTelemetry tracing for GraphQL operations
type GraphQLTracingExtension struct{}

// ExtensionName returns the name of the extension
func (e GraphQLTracingExtension) ExtensionName() string {
	return "GraphQLTracing"
}

// Validate validates the extension configuration
func (e GraphQLTracingExtension) Validate(schema graphql.ExecutableSchema) error {
	return nil
}

// InterceptOperation traces GraphQL operations
func (e GraphQLTracingExtension) InterceptOperation(ctx context.Context, next graphql.OperationHandler) graphql.ResponseHandler {
	rc := graphql.GetOperationContext(ctx)
	operationName, fetchName := operationNames(rc.OperationName)

	attrs := []attribute.KeyValue{
		attribute.String("graphql.operation.name", operationName),
		attribute.String("graphql.operation.type", string(rc.Operation.Operation)),
		attribute.String("graphql.document", rc.RawQuery),
	}
	if fetchName != "" {
		attrs = append(attrs, attribute.String("graphql.subgraph.fetch_name", fetchName))
	}

	tracer := tracing.GetTracer(ctx)
	ctx, span := tracer.Start(ctx, "GraphQL "+string(rc.Operation.Operation),
		trace.WithAttributes(attrs...),
		trace.WithSpanKind(trace.SpanKindServer),
		tracing.GetEnvironmentAttribute(),
	)
	defer span.End()

	// Log GraphQL operation start
	log := logger.FromCtx(ctx)
	log.Info().
		Str("operation_name", operationName).
		Str("operation_type", string(rc.Operation.Operation)).
		Msg("GraphQL operation started")

	responseHandler := next(ctx)

	return func(ctx context.Context) *graphql.Response {
		response := responseHandler(ctx)

		// Log any GraphQL errors
		if response.Errors != nil && len(response.Errors) > 0 {
			for _, err := range response.Errors {
				span.RecordError(err)
				log.Error().
					Err(err).
					Str("operation_name", operationName).
					Msg("GraphQL operation error")
			}
		}

		log.Info().
			Str("operation_name", operationName).
			Str("operation_type", string(rc.Operation.Operation)).
			Msg("GraphQL operation completed")

		return response
	}
}

// operationNames returns the client operation name for rc.OperationName and,
// when the router named the request as a subgraph fetch, that fetch name.
//
// Cosmo Router, with engine.enable_subgraph_fetch_operation_name on, names each
// subgraph request $OperationName__$SubgraphName__$FetchID, e.g.
// CharactersAndStaffByAnimeId__anime_api__0. Recording that verbatim as
// graphql.operation.name would make an exact-match search for the client's
// operation miss, so it is split back: the client name goes on
// graphql.operation.name and the full fetch name on graphql.subgraph.fetch_name.
//
// Anything not in that shape -- a direct call that skips the router, or an
// anonymous fetch -- is returned unchanged with an empty fetch name.
func operationNames(name string) (operation string, fetch string) {
	parts := strings.Split(name, "__")
	if len(parts) < 3 {
		return name, ""
	}

	fetchID := parts[len(parts)-1]
	subgraph := parts[len(parts)-2]
	if fetchID == "" || subgraph == "" || strings.Trim(fetchID, "0123456789") != "" {
		return name, ""
	}

	// Split from the right: a client operation name may itself contain "__".
	operation = strings.Join(parts[:len(parts)-2], "__")
	if operation == "" {
		return name, ""
	}

	return operation, name
}

// InterceptField traces only root-level GraphQL field resolutions
// Skips tracing for nested/scalar fields to reduce trace noise
func (e GraphQLTracingExtension) InterceptField(ctx context.Context, next graphql.Resolver) (interface{}, error) {
	fc := graphql.GetFieldContext(ctx)

	// Only trace root-level resolvers (Query/Mutation/Subscription fields)
	// Skip tracing for nested object fields and scalar fields
	isRootField := fc.Field.ObjectDefinition.Name == "Query" ||
		fc.Field.ObjectDefinition.Name == "Mutation" ||
		fc.Field.ObjectDefinition.Name == "Subscription"

	if !isRootField {
		// Skip tracing for non-root fields
		return next(ctx)
	}

	tracer := tracing.GetTracer(ctx)
	ctx, span := tracer.Start(ctx, "GraphQL Resolver: "+fc.Field.Name,
		trace.WithAttributes(
			attribute.String("graphql.field.name", fc.Field.Name),
			attribute.String("graphql.field.object", fc.Field.ObjectDefinition.Name),
			attribute.String("graphql.field.type", fc.Field.Definition.Type.String()),
		),
		trace.WithSpanKind(trace.SpanKindInternal),
		tracing.GetEnvironmentAttribute(),
	)
	defer span.End()

	result, err := next(ctx)

	if err != nil {
		span.RecordError(err)
		log := logger.FromCtx(ctx)
		log.Error().
			Err(err).
			Str("field_name", fc.Field.Name).
			Str("object_type", fc.Field.ObjectDefinition.Name).
			Msg("GraphQL field resolution error")
	}

	return result, err
}