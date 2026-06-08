from graphene import ObjectType, Schema


class Query(ObjectType):
    hello = "Hello, World!"


schema = Schema(query=Query)
