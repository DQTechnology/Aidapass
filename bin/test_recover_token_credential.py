import importlib.util
import pathlib
import unittest


MODULE_PATH = pathlib.Path(__file__).with_name("recover_token_credential.py")
SPEC = importlib.util.spec_from_file_location("recover_token_credential", MODULE_PATH)
MODULE = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(MODULE)


class RecoverTokenCredentialTests(unittest.TestCase):
    def test_recover_token_from_valid_vector(self):
        username = "nu1_testvector"
        password = (
            "np1."
            "AAECAwQFBgcICQoLDA0ODw."
            "EBESExQVFhcYGRob."
            "ICEiIyQlJicoKSorLC0uLzAxMjM0NTY3ODk6Ozw9Pj8."
            "yJKSxidkk5fcquCkyfnuua5B0IRUtcpH4P9nffVPQVxQMJo"
        )

        token = MODULE.recover_token_from_credential_v1(username, password)

        self.assertEqual(token, "test-real-token-123")

    def test_rejects_invalid_username_prefix(self):
        with self.assertRaises(ValueError):
            MODULE.recover_token_from_credential_v1("bad_user", "np1.invalid")


if __name__ == "__main__":
    unittest.main()
