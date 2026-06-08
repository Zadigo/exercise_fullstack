from django.conf import settings
import pathlib


def pytest_configure(config):
    base_dir = pathlib.Path(__file__).resolve().parent
    settings.configure(
        SECRET_KEY='test-secret-key',
        BASE_DIR=base_dir,
        DEBUG=True,
        ROOT_URLCONF='cart.urls',
        WSGI_APPLICATION='cart.wsgi.application',
        DATABASES={
            'default': {
                'ENGINE': 'django.db.backends.sqlite3',
                'NAME': base_dir / 'db.sqlite3',
            }
        },
        INSTALLED_APPS=[
            'django.contrib.admin',
            'django.contrib.auth',
            'django.contrib.contenttypes',
            'django.contrib.sessions',
            'django.contrib.messages',
            'django.contrib.staticfiles',
            'products'
        ],
    )
