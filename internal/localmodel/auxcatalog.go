package localmodel

// Downloadable local auxiliary models per class (Lucas
// 2026-12-24, M-437): the same classes OpenRouter offers can run
// on the person's own machine when the hardware allows, so Chase
// does not depend on an API or spend balance. Nothing is
// preloaded: each model downloads only after the person confirms,
// from Hugging Face, resumable, with verified license, exact size
// and SHA-256 (Download enforces all three). Engines are external
// optional binaries (llama.cpp, whisper.cpp, Piper, ONNX) invoked
// by Chase, never CGO inside the Go binary, so portability and
// the light weight stay intact. Where no honest local engine
// exists for humble hardware (image/video generation), the class
// stays API-optional and Chase says so.

import (
	"fmt"
	"os"
	"path/filepath"
)

// LocalAux is one downloadable local model for an auxiliary class.
type LocalAux struct {
	Class     string // embeddings | rerank | transcription | speech | decision | text | vision
	Engine    string // external engine that serves it
	Tier      string // minimo | equilibrio | calidad
	Dimension int    // embeddings only; index is versioned by model_id+dimension
	MinRAMGB  float64
	NoteES    string
	Model     Model
	Available bool // false = declared not ready, never faked
}

var LocalAuxCatalog = []LocalAux{
	{
		Class: "embeddings", Tier: "equilibrio", Dimension: 768, Engine: "llama.cpp (llama-server --embedding)",
		MinRAMGB: 1, Available: true,
		NoteES: "memoria por significado en tu equipo, sin API; índice versionado por modelo y dimensión",
		Model: Model{
			ID: "nomic-embed-text-v1.5-q4km", Name: "Nomic Embed Text v1.5 Q4_K_M",
			File:      "nomic-embed-text-v1.5.Q4_K_M.gguf",
			URL:       "https://huggingface.co/nomic-ai/nomic-embed-text-v1.5-GGUF/resolve/main/nomic-embed-text-v1.5.Q4_K_M.gguf",
			SizeBytes: 84106624, SHA256: "d4e388894e09cf3816e8b0896d81d265b55e7a9fff9ab03fe8bf4ef5e11295ac",
			License: "Apache-2.0", Verified: "2026-12-24",
		},
	},
	{
		Class: "transcription", Engine: "whisper.cpp",
		MinRAMGB: 1, Available: true,
		NoteES: "entender notas de voz en tu equipo, sin subir el audio; ideal para audios sensibles o mala conexión",
		Model: Model{
			ID: "whisper-small-q5_1", Name: "Whisper small q5_1 (whisper.cpp)",
			File:      "ggml-small-q5_1.bin",
			URL:       "https://huggingface.co/ggerganov/whisper.cpp/resolve/main/ggml-small-q5_1.bin",
			SizeBytes: 190085487, SHA256: "ae85e4a935d7a567bd102fe55afc16bb595bdb618e11b2fc7591bc08120411bb",
			License: "MIT", Verified: "2026-12-24",
		},
	},
	{
		Class: "rerank", Engine: "ONNX Runtime (binario externo)",
		MinRAMGB: 1, Available: true,
		NoteES: "orden fino de búsqueda en tu equipo; BM25 local va primero y el orden es relativo, sin umbral fijo",
		Model: Model{
			ID: "ms-marco-minilm-l6-v2-quint8", Name: "MS MARCO MiniLM L6 v2 (ONNX quint8)",
			File:      "model_quint8_avx2.onnx",
			URL:       "https://huggingface.co/cross-encoder/ms-marco-MiniLM-L-6-v2/resolve/main/onnx/model_quint8_avx2.onnx",
			SizeBytes: 23200716, SHA256: "c80a8b34256ea453093d612e3ac48d3d965a0c0a48c7906709af8b8e28461bf9",
			License: "Apache-2.0", Verified: "2026-12-24",
		},
	},
	{
		Class: "speech", Engine: "Piper (binario externo)",
		MinRAMGB: 1, Available: true,
		NoteES: "voz en español en tu equipo; verifica la licencia de la voz antes de redistribuirla",
		Model: Model{
			ID: "piper-es-davefx-medium", Name: "Piper es_ES davefx medium",
			File:      "es_ES-davefx-medium.onnx",
			URL:       "https://huggingface.co/rhasspy/piper-voices/resolve/main/es/es_ES/davefx/medium/es_ES-davefx-medium.onnx",
			SizeBytes: 63221984, SHA256: "d2c9224e122321aac3c33343957fff4d0f465226cb74c66b0f520ca3f8c0dd07",
			License: "MIT", Verified: "2026-12-24",
		},
	},
	{
		Class: "decision", Engine: "llama.cpp (motor propio de Chase)",
		MinRAMGB: 2, Available: true,
		NoteES: "clasificar y responder sí o no con el modelo local de Chase, solo como herramienta y nunca antes que el modelo principal",
		Model:  Catalog[0],
	},
	{
		Class: "image", Engine: "", MinRAMGB: 0, Available: false,
		NoteES: "generar imagen en un PC humilde no es honesto prometerlo; API opcional con confirmación de costo",
	},
	{
		Class: "video_generation", Engine: "", MinRAMGB: 0, Available: false,
		NoteES: "generar video local exige GPU dedicada; apagado por defecto, API opcional asíncrona",
	},
	// M-441: embeddings ampliados, varias familias abiertas.
	{Class: "embeddings", Tier: "minimo", Dimension: 384, Engine: "ONNX Runtime (binario externo)", MinRAMGB: 1, Available: true,
		NoteES: "embeddings pequeños en inglés; índice versionado por modelo y dimensión 384; español débil, declarado",
		Model:  Model{ID: "bge-small-en-v1.5-onnx", Name: "BGE small EN v1.5 (ONNX)", File: "model.onnx", URL: "https://huggingface.co/BAAI/bge-small-en-v1.5/resolve/main/onnx/model.onnx", SizeBytes: 133093490, SHA256: "828e1496d7fabb79cfa4dcd84fa38625c0d3d21da474a00f08db0f559940cf35", License: "MIT", Verified: "2026-12-24"}},
	{Class: "embeddings", Tier: "equilibrio", Dimension: 384, Engine: "ONNX Runtime (binario externo)", MinRAMGB: 1, Available: true,
		NoteES: "embeddings multilingües con español; índice versionado por modelo y dimensión 384",
		Model:  Model{ID: "multilingual-e5-small-qint8", Name: "Multilingual E5 small qint8 (ONNX)", File: "model_qint8_avx512_vnni.onnx", URL: "https://huggingface.co/intfloat/multilingual-e5-small/resolve/main/onnx/model_qint8_avx512_vnni.onnx", SizeBytes: 118346824, SHA256: "dd476dd0c2514e9b9be83aeb3853fac0763e0bdf4a71645407587d77c48a2d88", License: "MIT", Verified: "2026-12-24"}},
	{Class: "embeddings", Tier: "equilibrio", Dimension: 768, Engine: "ONNX Runtime (binario externo)", MinRAMGB: 2, Available: true,
		NoteES: "embeddings multilingües base con español; índice versionado por modelo y dimensión 768",
		Model:  Model{ID: "multilingual-e5-base-qint8", Name: "Multilingual E5 base qint8 (ONNX)", File: "model_qint8_avx512_vnni.onnx", URL: "https://huggingface.co/intfloat/multilingual-e5-base/resolve/main/onnx/model_qint8_avx512_vnni.onnx", SizeBytes: 278686411, SHA256: "2523551878658b305550d8759443822dbfda9ed9c8012ef2c354ba2c5b9de503", License: "MIT", Verified: "2026-12-24"}},
	{Class: "embeddings", Tier: "calidad", Dimension: 1024, Engine: "ONNX Runtime (binario externo)", MinRAMGB: 4, Available: true,
		NoteES: "embeddings grandes en inglés; índice versionado por modelo y dimensión 1024; español sin probar",
		Model:  Model{ID: "mxbai-embed-large-v1-q", Name: "MXBAI Embed Large v1 cuantizado (ONNX)", File: "model_quantized.onnx", URL: "https://huggingface.co/mixedbread-ai/mxbai-embed-large-v1/resolve/main/onnx/model_quantized.onnx", SizeBytes: 336983163, SHA256: "11bda26d2ee754b20d46c90d0fae7eb5a71e0f947e74261afd6ad640ebbcfa7f", License: "Apache-2.0", Verified: "2026-12-24"}},
	{Class: "rerank", Tier: "calidad", Engine: "ONNX Runtime (binario externo)", MinRAMGB: 4, Available: true,
		NoteES: "rerank multilingüe grande; orden relativo sin umbral fijo; español sin probar en Chase",
		Model:  Model{ID: "bge-reranker-base-onnx", Name: "BGE Reranker Base (ONNX)", File: "model.onnx", URL: "https://huggingface.co/BAAI/bge-reranker-base/resolve/main/onnx/model.onnx", SizeBytes: 1112459588, SHA256: "15b9a8c3da82eddf263df571281166e00e9308fe19d077084b642ebfcaf06d2b", License: "MIT", Verified: "2026-12-24"}},
	{Class: "transcription", Tier: "minimo", Engine: "whisper.cpp", MinRAMGB: 1, Available: true,
		NoteES: "transcripción mínima para equipos humildes; español básico, declarado",
		Model:  Model{ID: "whisper-tiny-q5_1", Name: "Whisper tiny q5_1 (whisper.cpp)", File: "ggml-tiny-q5_1.bin", URL: "https://huggingface.co/ggerganov/whisper.cpp/resolve/main/ggml-tiny-q5_1.bin", SizeBytes: 32152673, SHA256: "818710568da3ca15689e31a743197b520007872ff9576237bda97bd1b469c3d7", License: "MIT", Verified: "2026-12-24"}},
	{Class: "transcription", Tier: "equilibrio", Engine: "whisper.cpp", MinRAMGB: 1, Available: true,
		NoteES: "transcripción base en tu equipo, sin subir el audio",
		Model:  Model{ID: "whisper-base-q5_1", Name: "Whisper base q5_1 (whisper.cpp)", File: "ggml-base-q5_1.bin", URL: "https://huggingface.co/ggerganov/whisper.cpp/resolve/main/ggml-base-q5_1.bin", SizeBytes: 59707625, SHA256: "422f1ae452ade6f30a004d7e5c6a43195e4433bc370bf23fac9cc591f01a8898", License: "MIT", Verified: "2026-12-24"}},
	{Class: "transcription", Tier: "calidad", Engine: "whisper.cpp", MinRAMGB: 4, Available: true,
		NoteES: "transcripción de calidad para equipos con buena memoria, sin subir el audio",
		Model:  Model{ID: "whisper-large-v3-turbo-q5_0", Name: "Whisper large-v3-turbo q5_0 (whisper.cpp)", File: "ggml-large-v3-turbo-q5_0.bin", URL: "https://huggingface.co/ggerganov/whisper.cpp/resolve/main/ggml-large-v3-turbo-q5_0.bin", SizeBytes: 574041195, SHA256: "394221709cd5ad1f40c46e6031ca61bce88931e6e088c188294c6d5a55ffa7e2", License: "MIT", Verified: "2026-12-24"}},
	{Class: "speech", Tier: "minimo", Engine: "Piper (binario externo)", MinRAMGB: 1, Available: true,
		NoteES: "voz en español de México muy liviana; verifica la licencia de la voz antes de redistribuirla",
		Model:  Model{ID: "piper-es-mx-ald-xlow", Name: "Piper es_MX ald x_low", File: "es_MX-ald-x_low.onnx", URL: "https://huggingface.co/rhasspy/piper-voices/resolve/main/es/es_MX/ald/x_low/es_MX-ald-x_low.onnx", SizeBytes: 20986952, SHA256: "d8aae54aee9eafb37fb85d6da676facafca31c2d84d11acdca1a5b6dd82b1df6", License: "MIT", Verified: "2026-12-24"}},
	{Class: "speech", Tier: "calidad", Engine: "Kokoro ONNX (binario externo)", MinRAMGB: 2, Available: true,
		NoteES: "voz de calidad local; español sin probar en Chase, declarado",
		Model:  Model{ID: "kokoro-82m-q8f16", Name: "Kokoro 82M q8f16 (ONNX)", File: "model_q8f16.onnx", URL: "https://huggingface.co/onnx-community/Kokoro-82M-v1.0-ONNX/resolve/main/onnx/model_q8f16.onnx", SizeBytes: 86033585, SHA256: "04c658aec1b6008857c2ad10f8c589d4180d0ec427e7e6118ceb487e215c3cd0", License: "Apache-2.0", Verified: "2026-12-24"}},
	{Class: "decision", Tier: "equilibrio", Engine: "llama.cpp (motor propio de Chase)", MinRAMGB: 4, Available: true,
		NoteES: "tomador de decisiones local con salida cerrada validada, solo como herramienta en puntos cerrados, nunca antes que el modelo principal; modo sombra y registro antes de confiar",
		Model:  Catalog[1]},
	{Class: "decision", Tier: "calidad", Engine: "llama.cpp (motor propio de Chase)", MinRAMGB: 10, Available: true,
		NoteES: "decisión local de calidad 7B con salida cerrada validada y umbrales; nunca enrutador antes del modelo principal",
		Model:  Catalog[4]},
	{Class: "vision", Tier: "equilibrio", Engine: "", MinRAMGB: 8, Available: false,
		NoteES: "entender imágenes local queda declarado no listo hasta motor y prueba en español verificados; API opcional o modelo principal con visión",
	},
}

// LocalTextCandidates are downloadable local text models under
// evaluation, NOT recommendations. pengsonal/DeepSeek-V4-All-
// Devices-GGUF (checked 2026-12-24: 9 likes, 101 downloads) does
// not host an official DeepSeek V4: its 4B/9B files are Qwen3.5
// distills labelled UNCENSORED-heretic. The card declares
// license other/mixed-mit-apache-2.0 while its sources section
// attributes the hosted files to an Apache-2.0 chain (Qwen base,
// xtools-at heretic, mradermacher GGUF, each card apache-2.0
// when checked). Until that chain is verified end to end and
// Spanish quality is tested on real hardware, every entry stays
// Available=false: catalogued with exact size, SHA-256 and RAM
// floor (file + ~2 GB) for a future confirmed, resumable
// download, never preloaded and never auto-picked. Matching
// mmproj vision files exist (4B 366895008 bytes, 9B 624230112
// bytes) and are not catalogued until the same gate passes.
var LocalTextCandidates = []LocalAux{
	{Class: "text", Engine: "llama.cpp (motor propio de Chase)", MinRAMGB: 5, Available: false,
		NoteES: "candidato en evaluación, no recomendado: destilado Qwen3.5 4B uncensored-heretic, no es DeepSeek V4 oficial; licencia other/mixed por verificar en la cadena y español sin probar",
		Model:  Model{ID: "qwen35-4b-heretic-q3_k_m", Name: "Destilado Qwen3.5 4B uncensored-heretic Q3_K_M (candidato, no DeepSeek V4 oficial)", File: "DeepSeek-V4-Pro-Qwen3.5-4B-UNCENSORED-heretic.Q3_K_M.gguf", URL: "https://huggingface.co/pengsonal/DeepSeek-V4-All-Devices-GGUF/resolve/main/DeepSeek-V4-Pro-Qwen3.5-4B-UNCENSORED-heretic.Q3_K_M.gguf", SizeBytes: 2318809152, SHA256: "cdf56f772febcbbde7b282c75b697500a87841ed9f3f0086f970995f5be4225d", License: "other/mixed-mit-apache-2.0 (por verificar)", Verified: "2026-12-24"}},
	{Class: "text", Engine: "llama.cpp (motor propio de Chase)", MinRAMGB: 5, Available: false,
		NoteES: "candidato en evaluación, no recomendado: destilado Qwen3.5 4B uncensored-heretic, no es DeepSeek V4 oficial; licencia other/mixed por verificar en la cadena y español sin probar",
		Model:  Model{ID: "qwen35-4b-heretic-q4_k_m", Name: "Destilado Qwen3.5 4B uncensored-heretic Q4_K_M (candidato, no DeepSeek V4 oficial)", File: "DeepSeek-V4-Pro-Qwen3.5-4B-UNCENSORED-heretic.Q4_K_M.gguf", URL: "https://huggingface.co/pengsonal/DeepSeek-V4-All-Devices-GGUF/resolve/main/DeepSeek-V4-Pro-Qwen3.5-4B-UNCENSORED-heretic.Q4_K_M.gguf", SizeBytes: 2783449152, SHA256: "1f4fc7260a536f3fbbb9bf23fe85f6fe7e544b7a858bedb6fc7f7000e7622b81", License: "other/mixed-mit-apache-2.0 (por verificar)", Verified: "2026-12-24"}},
	{Class: "text", Engine: "llama.cpp (motor propio de Chase)", MinRAMGB: 6, Available: false,
		NoteES: "candidato en evaluación, no recomendado: destilado Qwen3.5 4B uncensored-heretic, no es DeepSeek V4 oficial; licencia other/mixed por verificar en la cadena y español sin probar",
		Model:  Model{ID: "qwen35-4b-heretic-q6_k", Name: "Destilado Qwen3.5 4B uncensored-heretic Q6_K (candidato, no DeepSeek V4 oficial)", File: "DeepSeek-V4-Pro-Qwen3.5-4B-UNCENSORED-heretic.Q6_K.gguf", URL: "https://huggingface.co/pengsonal/DeepSeek-V4-All-Devices-GGUF/resolve/main/DeepSeek-V4-Pro-Qwen3.5-4B-UNCENSORED-heretic.Q6_K.gguf", SizeBytes: 3563030592, SHA256: "9a8c0eb8fb8fe19a3d5805b7a477ed04cbeae2cf151139f7360e533521b693d4", License: "other/mixed-mit-apache-2.0 (por verificar)", Verified: "2026-12-24"}},
	{Class: "text", Engine: "llama.cpp (motor propio de Chase)", MinRAMGB: 7, Available: false,
		NoteES: "candidato en evaluación, no recomendado: destilado Qwen3.5 4B uncensored-heretic, no es DeepSeek V4 oficial; licencia other/mixed por verificar en la cadena y español sin probar",
		Model:  Model{ID: "qwen35-4b-heretic-q8_0", Name: "Destilado Qwen3.5 4B uncensored-heretic Q8_0 (candidato, no DeepSeek V4 oficial)", File: "DeepSeek-V4-Pro-Qwen3.5-4B-UNCENSORED-heretic.Q8_0.gguf", URL: "https://huggingface.co/pengsonal/DeepSeek-V4-All-Devices-GGUF/resolve/main/DeepSeek-V4-Pro-Qwen3.5-4B-UNCENSORED-heretic.Q8_0.gguf", SizeBytes: 4610582592, SHA256: "0ddb4fa7bb5fc1766e767b3592d6eae0a912f734b19048089b9ef3d95039d3c8", License: "other/mixed-mit-apache-2.0 (por verificar)", Verified: "2026-12-24"}},
	{Class: "text", Engine: "llama.cpp (motor propio de Chase)", MinRAMGB: 7, Available: false,
		NoteES: "candidato en evaluación, no recomendado: destilado Qwen3.5 9B uncensored-heretic, no es DeepSeek V4 oficial; licencia other/mixed por verificar en la cadena y español sin probar",
		Model:  Model{ID: "qwen35-9b-heretic-q3_k_m", Name: "Destilado Qwen3.5 9B uncensored-heretic Q3_K_M (candidato, no DeepSeek V4 oficial)", File: "DeepSeek-V4-Pro-Qwen3.5-9B-UNCENSORED-heretic.Q3_K_M.gguf", URL: "https://huggingface.co/pengsonal/DeepSeek-V4-All-Devices-GGUF/resolve/main/DeepSeek-V4-Pro-Qwen3.5-9B-UNCENSORED-heretic.Q3_K_M.gguf", SizeBytes: 4737611616, SHA256: "fc4da244a865eeb4203c86c9b0240e7e181d7723d400d5f2bb6f84ffbdf7d889", License: "other/mixed-mit-apache-2.0 (por verificar)", Verified: "2026-12-24"}},
	{Class: "text", Engine: "llama.cpp (motor propio de Chase)", MinRAMGB: 8, Available: false,
		NoteES: "candidato en evaluación, no recomendado: destilado Qwen3.5 9B uncensored-heretic, no es DeepSeek V4 oficial; licencia other/mixed por verificar en la cadena y español sin probar",
		Model:  Model{ID: "qwen35-9b-heretic-q4_k_m", Name: "Destilado Qwen3.5 9B uncensored-heretic Q4_K_M (candidato, no DeepSeek V4 oficial)", File: "DeepSeek-V4-Pro-Qwen3.5-9B-UNCENSORED-heretic.Q4_K_M.gguf", URL: "https://huggingface.co/pengsonal/DeepSeek-V4-All-Devices-GGUF/resolve/main/DeepSeek-V4-Pro-Qwen3.5-9B-UNCENSORED-heretic.Q4_K_M.gguf", SizeBytes: 5780092768, SHA256: "b4363b5710a29a03cab49bc10df92ca688f891eba1a63cae912e4d96f3fd7a65", License: "other/mixed-mit-apache-2.0 (por verificar)", Verified: "2026-12-24"}},
	{Class: "text", Engine: "llama.cpp (motor propio de Chase)", MinRAMGB: 10, Available: false,
		NoteES: "candidato en evaluación, no recomendado: destilado Qwen3.5 9B uncensored-heretic, no es DeepSeek V4 oficial; licencia other/mixed por verificar en la cadena y español sin probar",
		Model:  Model{ID: "qwen35-9b-heretic-q6_k", Name: "Destilado Qwen3.5 9B uncensored-heretic Q6_K (candidato, no DeepSeek V4 oficial)", File: "DeepSeek-V4-Pro-Qwen3.5-9B-UNCENSORED-heretic.Q6_K.gguf", URL: "https://huggingface.co/pengsonal/DeepSeek-V4-All-Devices-GGUF/resolve/main/DeepSeek-V4-Pro-Qwen3.5-9B-UNCENSORED-heretic.Q6_K.gguf", SizeBytes: 7558903648, SHA256: "a0abb45272377b819c80dcf666e32f5249e7afda1f22cd1bed930baa35a785da", License: "other/mixed-mit-apache-2.0 (por verificar)", Verified: "2026-12-24"}},
	{Class: "text", Engine: "llama.cpp (motor propio de Chase)", MinRAMGB: 12, Available: false,
		NoteES: "candidato en evaluación, no recomendado: destilado Qwen3.5 9B uncensored-heretic, no es DeepSeek V4 oficial; licencia other/mixed por verificar en la cadena y español sin probar",
		Model:  Model{ID: "qwen35-9b-heretic-q8_0", Name: "Destilado Qwen3.5 9B uncensored-heretic Q8_0 (candidato, no DeepSeek V4 oficial)", File: "DeepSeek-V4-Pro-Qwen3.5-9B-UNCENSORED-heretic.Q8_0.gguf", URL: "https://huggingface.co/pengsonal/DeepSeek-V4-All-Devices-GGUF/resolve/main/DeepSeek-V4-Pro-Qwen3.5-9B-UNCENSORED-heretic.Q8_0.gguf", SizeBytes: 9786062688, SHA256: "75109e50a24e435e0670b5d8154f5507207d1566bff85ba58c6f02dcc2fdb840", License: "other/mixed-mit-apache-2.0 (por verificar)", Verified: "2026-12-24"}},
}

// LocalAuxOptions returns every catalogued local option for a
// class that fits this machine, smallest first, so the person
// chooses by tier: local downloaded, OpenRouter with their key,
// or off. Local is preferred when it serves.
func LocalAuxOptions(class string, h Hardware) []LocalAux {
	var out []LocalAux
	for _, la := range LocalAuxCatalog {
		if la.Class != class || !la.Available {
			continue
		}
		if h.RAMGB > 0 && h.RAMGB+0.3 < la.MinRAMGB {
			continue
		}
		out = append(out, la)
	}
	return out
}

// LocalAuxFor returns the best downloadable local option for a
// class on this machine (largest tier that fits).
func LocalAuxFor(class string, h Hardware) (LocalAux, bool, string) {
	opts := LocalAuxOptions(class, h)
	if len(opts) > 0 {
		la := opts[len(opts)-1]
		return la, true, la.NoteES
	}
	for _, la := range LocalAuxCatalog {
		if la.Class != class {
			continue
		}
		if !la.Available {
			return la, false, la.NoteES
		}
		return la, false, fmt.Sprintf("este equipo tiene %.1f GB de RAM y %s pide %.0f GB; mejor API opcional o herramientas locales", h.RAMGB, la.Model.Name, la.MinRAMGB)
	}
	return LocalAux{}, false, "sin modelo local catalogado para esa clase"
}

// DownloadLocalAux downloads one class model after confirmation.
// The caller owns the confirmation; this never runs by itself.
func DownloadLocalAux(class, dir string, progress func(done, total int64)) (string, error) {
	la, ok, why := LocalAuxFor(class, Detect())
	if !ok {
		return "", fmt.Errorf("%s", why)
	}
	if err := validateCatalogModel(la.Model); err != nil {
		return "", err
	}
	return Download(la.Model, dir, progress)
}

// AuxPackIDs is the balanced local auxiliary pack Chase downloads
// together with the main local model (Lucas 2026-12-26, M-627):
// one small own model per class that has an honest local engine,
// ~360 MB total, instead of pointing every auxiliary slot at the
// main model. decision/text stay on the main local model and are
// declared as such; image/video stay API-optional.
var AuxPackIDs = []string{
	"nomic-embed-text-v1.5-q4km",   // embeddings 84 MB, llama.cpp --embedding
	"whisper-small-q5_1",           // transcription 190 MB, whisper.cpp
	"piper-es-davefx-medium",       // speech 63 MB, Piper
	"ms-marco-minilm-l6-v2-quint8", // rerank 23 MB, ONNX
}

// LocalAuxPack returns the pack entries in download order.
func LocalAuxPack() []LocalAux {
	var out []LocalAux
	for _, id := range AuxPackIDs {
		for _, la := range LocalAuxCatalog {
			if la.Model.ID == id && la.Available {
				out = append(out, la)
			}
		}
	}
	return out
}

// AuxDir is where the local auxiliary models live, next to the
// main model, so a .part there never poses as main-model progress.
func AuxDir(modelDir string) string { return filepath.Join(modelDir, "auxiliares") }

// AuxPackItem is the measured on-disk state of one pack model.
type AuxPackItem struct {
	Class   string
	ModelID string
	Name    string
	Engine  string
	Path    string
	Present bool // file exists with the exact catalogued size
	Bytes   int64
}

// AuxPackStatus measures the pack on disk; it never trusts config
// claims. Present means exact size, the same gate Download uses.
func AuxPackStatus(modelDir string) []AuxPackItem {
	var out []AuxPackItem
	for _, la := range LocalAuxPack() {
		path := filepath.Join(AuxDir(modelDir), la.Model.File)
		it := AuxPackItem{Class: la.Class, ModelID: la.Model.ID, Name: la.Model.Name,
			Engine: la.Engine, Path: path}
		if fi, err := os.Stat(path); err == nil && !fi.IsDir() {
			it.Bytes = fi.Size()
			it.Present = fi.Size() == la.Model.SizeBytes
		}
		out = append(out, it)
	}
	return out
}

// DownloadLocalAuxPack downloads every missing pack model after
// the owner confirmed the local install. Already-present models
// are reused (Download verifies size+SHA-256 and resumes .part).
// Progress is aggregate bytes across the whole pack. A failure in
// one class does not abort the rest: the returned error names the
// classes that failed so the caller declares them honestly.
func DownloadLocalAuxPack(modelDir string, progress func(done, total int64)) ([]AuxPackItem, error) {
	pack := LocalAuxPack()
	var total int64
	for _, la := range pack {
		total += la.Model.SizeBytes
	}
	var doneBase int64
	var failed []string
	for _, la := range pack {
		if err := validateCatalogModel(la.Model); err != nil {
			failed = append(failed, la.Class+": "+err.Error())
			doneBase += la.Model.SizeBytes
			continue
		}
		base := doneBase
		_, err := Download(la.Model, AuxDir(modelDir), func(done, _ int64) {
			if progress != nil {
				progress(base+done, total)
			}
		})
		if err != nil {
			failed = append(failed, la.Class+": "+err.Error())
		}
		doneBase += la.Model.SizeBytes
		if progress != nil {
			progress(doneBase, total)
		}
	}
	if len(failed) > 0 {
		return AuxPackStatus(modelDir), fmt.Errorf("auxiliares locales incompletos: %s", joinSemicolon(failed))
	}
	return AuxPackStatus(modelDir), nil
}

func joinSemicolon(parts []string) string {
	out := ""
	for i, p := range parts {
		if i > 0 {
			out += "; "
		}
		out += p
	}
	return out
}
