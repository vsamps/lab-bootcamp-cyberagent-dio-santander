from flask import Flask, request, render_template_string
import sqlite3

app = Flask(__name__)

def init_db():
    conn = sqlite3.connect("laboratorio.db")
    conn.execute("CREATE TABLE IF NOT EXISTS users (id INTEGER PRIMARY KEY, username TEXT, password TEXT)")
    conn.execute("INSERT OR IGNORE INTO users VALUES (1, 'admin', 'senha_secreta')")
    conn.commit()
    conn.close()

@app.route("/", methods=["GET", "POST"])
def login():
    msg = ""
    if request.method == "POST":
        username = request.form["username"]
        password = request.form["password"]

        query = f"SELECT * FROM users WHERE username='{username}' AND password='{password}'"
        print(f"[DEBUG] Query executada: {query}")

        conn = sqlite3.connect("laboratorio.db")
        cursor = conn.cursor()
        cursor.execute(query)
        user = cursor.fetchone()
        conn.close()

        msg = f"Bem-vindo, {user[1]}!" if user else "Login falhou."
    return render_template_string("<form method='post'>Usuário:<input name='username'><br>Senha:<input name='password' type='password'><br><button>Entrar</button></form><p>{{ msg }}</p>", msg=msg)

init_db()
app.run(debug=True, host="127.0.0.1")
