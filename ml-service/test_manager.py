
from uuid import UUID

from app.model_manager import ModelManager


def main():
    manager = ModelManager()

    application_id = UUID(
        "66508f09-5e7e-46e8-bc04-74608925b2c8"
    )

    model1 = manager.get_model(application_id)
    model2 = manager.get_model(application_id)

    print("Model loaded successfully:", model1 is not None)
    print("Cached model reused:", model1 is model2)
    print("Cache size:", len(manager.cache))

if __name__ == "__main__":
    main()
