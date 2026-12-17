# Licencias: qué es de quién

[Español](licencias.md) · [English](licencias.en.md)

Autor: Lucas Mateo Tabares Franco. Revisado el 2026-12-16.
Detalle y puerta de adopción: [licencias-monetizacion.md](licencias-monetizacion.md).

| Pieza | Licencia | ¿Se redistribuye con Chase? |
|---|---|---|
| Chase (este repo, código y documentación) | MIT | Sí, es el producto |
| `github.com/iglm/lectura-web-universal` (única dependencia Go) | MIT, del mismo autor | Sí, como dependencia declarada en `go.mod` |
| Qwen2.5-0.5B y Qwen2.5-1.5B Instruct (pesos GGUF) | Apache-2.0 (Alibaba Cloud / equipo Qwen) | No van en el repo: Chase los descarga de Hugging Face solo si el dueño lo pide |
| Qwen2.5-3B | Qwen Research, solo investigación, sin uso comercial | No: no se recomienda ni se descarga |
| Tesseract4Android y tessdata_fast (español) en el APK | Apache-2.0 | Sí, en las compilaciones estables del APK, con su aviso |
| llama.cpp, Ollama, GPT4All, LocalAI | MIT | No: se conectan si el dueño ya los tiene, nunca se empaquetan |
| Jan, vLLM | Apache-2.0 | No: conexión opcional del dueño |
| LM Studio | Propietario | No: solo uso por cuenta del dueño, nunca empaquetado ni recomendado como base |
| GemBridge (mano externa opcional) | MIT | No: Chase funciona completo sin él |
| APIs de terceros (OpenRouter, Gemini, OpenAI, DeepSeek y demás) | Términos de cada proveedor, con la clave del dueño | No: Chase no revende ni incluye claves ni saldo |
| Alpine Linux en la ruta ChaseOS | Cada paquete con su licencia (kernel/BusyBox/apk-tools GPL-2.0, musl MIT, resto por paquete) | Hoy el dueño descarga Alpine de su fuente oficial; una futura USB precargada debe llevar licencias, avisos y la oferta de código fuente GPL con el medio |

Regla de la casa: solo se adopta herramienta con licencia permisiva
verificada (MIT, Apache-2.0, BSD o equivalente) antes de integrarla;
lo que no pasa la puerta se conecta como servicio del dueño o no entra.
