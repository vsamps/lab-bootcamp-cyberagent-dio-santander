from contextlib import closing
import os
import sqlite3
from flask import Flask, request, render_template_string
from werkzeug.security import check_password_hash, generate_password_hash

app = Flask(__name__)
DB_PATH = os.environ.get("LAB_DB_PATH", "laboratorio.db")

LOGIN_TEMPLATE = (
    "<form method='post'>"
    "Usuário:<input name='username'><br>"
    "Senha:<input name='password' type='password'><br>"
    "<button>Entrar</button>"
    "</form>"
    "<p>{{ msg }}</p>"
)


def init_db():
    """Inicializa a tabela de usuários e cria o admin apenas via variável de ambiente."""
    with closing(sqlite3.connect(DB_PATH)) as conn:
        with conn:
            conn.execute(
                """
                CREATE TABLE IF NOT EXISTS users (
                    id INTEGER PRIMARY KEY,
                    username TEXT UNIQUE NOT NULL,
                    password_hash TEXT NOT NULL
                )
                """
            )
            admin_password = os.environ.get("LAB_ADMIN_PASSWORD")
            if admin_password:
                conn.execute(
                    "INSERT OR IGNORE INTO users (username, password_hash) VALUES (?, ?)",
                    ("admin", generate_password_hash(admin_password)),
                )


@app.route("/", methods=["GET", "POST"])
def login():
    msg = ""
    if request.method == "POST":
        username = request.form.get("username", "").strip()
        password = request.form.get("password", "")

        if not username or not password:
            msg = "Usuário ou senha inválidos."
        else:
            with closing(sqlite3.connect(DB_PATH)) as conn:
                cursor = conn.cursor()
                cursor.execute(
                    "SELECT id, username, password_hash FROM users WHERE username = ?",
                    (username,),
                )
                user = cursor.fetchone()

            if user and check_password_hash(user[2], password):
                msg = f"Bem-vindo, {user[1]}!"
            else:
                msg = "Usuário ou senha inválidos."

    return render_template_string(LOGIN_TEMPLATE, msg=msg)


if __name__ == "__main__":
    init_db()
    app.run(debug=False, host="127.0.0.1")
