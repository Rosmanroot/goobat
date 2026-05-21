from fastapi import FastAPI
from pydantic import BaseModel
from rapidfuzz import process, utils as fuzz_utils
from sentence_transformers import SentenceTransformer, util
import torch
import json
import os

app = FastAPI()

# --- KONFIGURASI DATA ---
DB_FILE = "database.json"

# Fungsi untuk memuat data dari file (biar permanen)
def load_db():
    if os.path.exists(DB_FILE):
        with open(DB_FILE, "r") as f:
            return json.load(f)
    return [
        {"name": "Vitamin C 500mg", "desc": "menjaga daya tahan tubuh dan sariawan"},
        {"name": "Paracetamol", "desc": "meredakan demam, sakit kepala, dan pusing"},
        {"name": "Cetaphil", "desc": "pembersih wajah, melembapkan kulit sensitif"},
    ]

# Inisialisasi Data Global
database = load_db()
model = SentenceTransformer('all-MiniLM-L6-v2')

# Fungsi untuk refresh index AI (Embedding)
def refresh_indices():
    global product_names, product_full_text, corpus_embeddings
    product_names = [p["name"] for p in database]
    product_full_text = [f"{p['name']} {p['desc']}" for p in database]
    corpus_embeddings = model.encode(product_full_text, convert_to_tensor=True)

# Jalankan refresh pertama kali saat startup
refresh_indices()

# --- MODEL DATA ---
class SearchQuery(BaseModel):
    keyword: str

class Product(BaseModel):
    name: str
    desc: str

# --- ENDPOINT ---

# 1. Endpoint untuk Mencari Produk
@app.post("/search")
async def ai_search(query: SearchQuery):
    q = query.keyword.strip().lower()
    if not q: return {"results": []}

    # Fuzzy Search (Typo)
    fuzzy_results = process.extract(
        q, product_names, limit=3, processor=fuzz_utils.default_process
    )
    matches = [res[0] for res in fuzzy_results if res[1] > 60]

    # Semantic Search (Makna/Gejala)
    query_embedding = model.encode(q, convert_to_tensor=True)
    cosine_scores = util.cos_sim(query_embedding, corpus_embeddings)[0]
    top_results = torch.topk(cosine_scores, k=min(2, len(database)))
    
    for score, idx in zip(top_results.values, top_results.indices):
        if score > 0.35:
            name = database[idx.item()]["name"]
            if name not in matches:
                matches.append(name)

    return {"results": matches[:5]}

# 2. Endpoint untuk Menambah Produk Baru secara Otomatis
@app.post("/add-product")
async def add_product(item: Product):
    global database
    
    # Simpan ke memori
    new_data = {"name": item.name, "desc": item.desc}
    database.append(new_data)
    
    # Simpan ke file fisik (JSON)
    with open(DB_FILE, "w") as f:
        json.dump(database, f, indent=4)
    
    # Update AI agar mengenali produk baru ini
    refresh_indices()
    
    return {
        "status": "success", 
        "message": f"Produk '{item.name}' berhasil ditambahkan dan AI telah diupdate!"
    }