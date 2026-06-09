from django.contrib import admin
from django.urls import include, path
from rest_framework_simplejwt.views import TokenObtainPairView, TokenRefreshView, token_obtain_pair, token_refresh
from graphene_django.views import GraphQLView
from django.views.decorators.csrf import csrf_exempt

urlpatterns = [
    path('accounts/v1/', include('accounts.urls')),
    path('v1/auth/token/', token_obtain_pair, name='token_obtain_pair'),
    path('v1/auth/token/refresh/', token_refresh, name='token_refresh'),
    path('graphql/', csrf_exempt(GraphQLView.as_view(graphiql=True))),
    path('admin/', admin.site.urls),
]
