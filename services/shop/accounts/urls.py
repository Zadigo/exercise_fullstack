from django.urls import re_path
from accounts.api.views import SignupApi

app_name = 'accounts'

urlpatterns = [
    re_path(r'^signup$', SignupApi.as_view(), name='signup')
]
