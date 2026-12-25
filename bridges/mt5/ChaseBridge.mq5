//+------------------------------------------------------------------+
//| ChaseBridge.mq5 — puente local Chase <-> MetaTrader 5            |
//|                                                                  |
//| Envía a Chase (http://127.0.0.1:8765 por defecto) el estado de  |
//| la cuenta, el tick, las velas del gráfico y las posiciones del   |
//| símbolo, y recoge comandos ("open"/"close") que Chase encole.   |
//|                                                                  |
//| SEGURIDAD                                                        |
//| - ReadOnly=true por defecto: reporta estado pero NO ejecuta      |
//|   ningún comando (responde ack ok=false). Solo ponlo en false    |
//|   si además habilitaste trading en Chase (servidor y adapter).   |
//| - Solo habla con 127.0.0.1 (la misma máquina). No contiene       |
//|   credenciales: el Token lo escribes tú en los inputs y debe     |
//|   ser el mismo que configuraste en Chase (mínimo 16 caracteres). |
//|                                                                  |
//| INSTALACIÓN                                                      |
//| 1. Copia este archivo a MQL5/Experts y compílalo en MetaEditor.  |
//| 2. En MT5: Herramientas > Opciones > Asesores Expertos >         |
//|    marca "Permitir WebRequest para las URL listadas" y añade     |
//|    exactamente la BridgeURL (http://127.0.0.1:8765).             |
//| 3. Arrastra el EA a un gráfico por cada símbolo que quieras      |
//|    reportar, pega el Token y activa "Algo Trading".              |
//| Nota: WebRequest no funciona en el Strategy Tester; usa un       |
//| gráfico en vivo o demo.                                          |
//+------------------------------------------------------------------+
#property strict
#property version "1.00"
#property description "Puente local de solo lectura (por defecto) entre Chase y MetaTrader 5"

input string BridgeURL      = "http://127.0.0.1:8765"; // URL local de Chase
input string Token          = "";                      // Token compartido con Chase (min. 16 caracteres)
input bool   ReadOnly       = true;                    // true = solo reporta, nunca ejecuta comandos
input int    PollSeconds    = 2;                       // Cada cuántos segundos enviar estado y pedir comandos
input int    CandlesToSend  = 100;                     // Velas recientes del gráfico a enviar
input ulong  MagicNumber    = 20261215;                // Magic de las órdenes abiertas por el puente
input int    SlippagePoints = 10;                      // Desviación máxima (puntos) al ejecutar

uint g_lastCycleMs = 0;

//+------------------------------------------------------------------+
//| Inicialización                                                   |
//+------------------------------------------------------------------+
int OnInit()
{
   if(StringLen(Token) < 16)
   {
      Print("ChaseBridge: el Token es obligatorio y debe tener al menos 16 caracteres. EA detenido.");
      return INIT_FAILED;
   }
   string urlLower = BridgeURL;
   StringToLower(urlLower);
   bool urlOK = (StringFind(urlLower, "https://") == 0) ||
                (StringFind(urlLower, "http://127.0.0.1") == 0) ||
                (StringFind(urlLower, "http://localhost") == 0) ||
                (StringFind(urlLower, "http://[::1]") == 0);
   if(!urlOK)
   {
      Print("ChaseBridge: BridgeURL insegura (", BridgeURL, "). Usa loopback http://127.0.0.1 o https:// para no exponer el Token.");
      return INIT_FAILED;
   }
   EventSetTimer(MathMax(1, PollSeconds));
   Print("ChaseBridge MT5 iniciado en ", _Symbol, " ", TimeframeStr(),
         ReadOnly ? " (SOLO LECTURA)" : " (TRADING HABILITADO)");
   return INIT_SUCCEEDED;
}

void OnDeinit(const int reason)
{
   EventKillTimer();
}

void OnTimer() { Cycle(); }
void OnTick()  { Cycle(); }

// Un ciclo = enviar estado + recoger comandos, con throttle PollSeconds.
void Cycle()
{
   uint now = GetTickCount();
   if(g_lastCycleMs != 0 && now - g_lastCycleMs < (uint)MathMax(1, PollSeconds) * 1000)
      return;
   g_lastCycleMs = now;
   SendState();
   PollCommands();
}

//+------------------------------------------------------------------+
//| HTTP local (WebRequest)                                          |
//+------------------------------------------------------------------+
bool HttpRequest(const string method, const string path, const string body, string &response)
{
   uchar post[], result[];
   string resultHeaders;
   if(StringLen(body) > 0)
      StringToCharArray(body, post, 0, StringLen(body), CP_UTF8);
   string headers = "Content-Type: application/json\r\nX-Chase-Token: " + Token + "\r\n";
   ResetLastError();
   int status = WebRequest(method, BridgeURL + path, headers, 5000, post, result, resultHeaders);
   if(status == -1)
   {
      Print("ChaseBridge: WebRequest ", method, " ", path, " falló, error ", GetLastError(),
            ". ¿Añadiste ", BridgeURL, " en Opciones > Asesores Expertos > WebRequest?");
      return false;
   }
   response = CharArrayToString(result, 0, WHOLE_ARRAY, CP_UTF8);
   if(status != 200)
   {
      Print("ChaseBridge: ", method, " ", path, " -> HTTP ", status, ": ", response);
      return false;
   }
   return true;
}

//+------------------------------------------------------------------+
//| Estado EA -> Chase                                               |
//+------------------------------------------------------------------+
void SendState()
{
   MqlTick tick;
   SymbolInfoTick(_Symbol, tick);

   string json = "{";
   json += "\"platform\":\"mt5\",";
   json += "\"account\":" + IntegerToString(AccountInfoInteger(ACCOUNT_LOGIN)) + ",";
   json += "\"balance\":" + DoubleToString(AccountInfoDouble(ACCOUNT_BALANCE), 2) + ",";
   json += "\"equity\":" + DoubleToString(AccountInfoDouble(ACCOUNT_EQUITY), 2) + ",";
   json += "\"currency\":\"" + JsonEscape(AccountInfoString(ACCOUNT_CURRENCY)) + "\",";
   json += "\"symbol\":\"" + JsonEscape(_Symbol) + "\",";
   json += "\"timeframe\":\"" + TimeframeStr() + "\",";
   json += "\"tick\":{\"bid\":" + DoubleToString(tick.bid, _Digits) +
           ",\"ask\":" + DoubleToString(tick.ask, _Digits) +
           ",\"time\":" + IntegerToString((long)tick.time) + "},";

   json += "\"candles\":[";
   MqlRates rates[];
   int copied = CopyRates(_Symbol, _Period, 0, CandlesToSend, rates);
   for(int i = 0; i < copied; i++)   // sin serie: vieja -> nueva
   {
      if(i > 0) json += ",";
      json += "{\"time\":" + IntegerToString((long)rates[i].time) +
              ",\"open\":" + DoubleToString(rates[i].open, _Digits) +
              ",\"high\":" + DoubleToString(rates[i].high, _Digits) +
              ",\"low\":" + DoubleToString(rates[i].low, _Digits) +
              ",\"close\":" + DoubleToString(rates[i].close, _Digits) +
              ",\"volume\":" + IntegerToString(rates[i].tick_volume) + "}";
   }
   json += "],";

   json += "\"positions\":[";
   bool first = true;
   for(int i = PositionsTotal() - 1; i >= 0; i--)
   {
      ulong ticket = PositionGetTicket(i);
      if(ticket == 0) continue;
      if(PositionGetString(POSITION_SYMBOL) != _Symbol) continue;
      if(!first) json += ",";
      first = false;
      json += "{\"ticket\":" + IntegerToString((long)ticket) +
              ",\"symbol\":\"" + JsonEscape(PositionGetString(POSITION_SYMBOL)) + "\"" +
              ",\"side\":\"" + (PositionGetInteger(POSITION_TYPE) == POSITION_TYPE_BUY ? "buy" : "sell") + "\"" +
              ",\"price\":" + DoubleToString(PositionGetDouble(POSITION_PRICE_OPEN), _Digits) +
              ",\"quantity\":" + DoubleToString(PositionGetDouble(POSITION_VOLUME), 2) +
              ",\"time\":" + IntegerToString(PositionGetInteger(POSITION_TIME)) + "}";
   }
   json += "]}";

   string response;
   HttpRequest("POST", "/mt/state", json, response);
}

string TimeframeStr()
{
   string tf = EnumToString(_Period);   // "PERIOD_M15" -> "M15"
   StringReplace(tf, "PERIOD_", "");
   return tf;
}

//+------------------------------------------------------------------+
//| Comandos Chase -> EA                                             |
//+------------------------------------------------------------------+
void PollCommands()
{
   string response;
   if(!HttpRequest("GET", "/mt/commands?platform=mt5", "", response))
      return;
   // Cada comando es un objeto JSON plano que empieza con "id":"...".
   int pos = 0;
   while(true)
   {
      int idPos = StringFind(response, "\"id\":\"", pos);
      if(idPos < 0) break;
      int next = StringFind(response, "\"id\":\"", idPos + 6);
      string segment = (next < 0) ? StringSubstr(response, idPos)
                                  : StringSubstr(response, idPos, next - idPos);
      HandleCommand(segment);
      if(next < 0) break;
      pos = next;
   }
}

void HandleCommand(const string segment)
{
   string id     = JsonGetString(segment, "id");
   string action = JsonGetString(segment, "action");
   if(id == "" || action == "") return;

   if(ReadOnly)
   {
      Ack(id, false, "read-only mode: command not executed", "");
      return;
   }
   if(action == "open")
      ExecuteOpen(id, segment);
   else if(action == "close")
      ExecuteClose(id, segment);
   else
      Ack(id, false, "unknown action: " + action, "");
}

void ExecuteOpen(const string id, const string segment)
{
   string symbol = JsonGetString(segment, "symbol");
   string side   = JsonGetString(segment, "side");
   string type   = JsonGetString(segment, "type");
   double lots   = JsonGetDouble(segment, "quantity");
   double price  = JsonGetDouble(segment, "price");
   double sl     = JsonGetDouble(segment, "stop_loss");
   double tp     = JsonGetDouble(segment, "take_profit");

   if(symbol == "" || lots <= 0 || sl <= 0)   // stop loss obligatorio, igual que en Chase
   {
      Ack(id, false, "invalid command: symbol, quantity > 0 and stop_loss > 0 are required", "");
      return;
   }
   bool isBuy = (side == "buy");
   if(!isBuy && side != "sell")
   {
      Ack(id, false, "invalid side: " + side, "");
      return;
   }

   MqlTradeRequest req;
   MqlTradeResult  res;
   ZeroMemory(req);
   ZeroMemory(res);
   req.symbol       = symbol;
   req.volume       = lots;
   req.deviation    = (ulong)SlippagePoints;
   req.magic        = MagicNumber;
   req.comment      = "ChaseBridge";
   req.type_filling = FillingMode(symbol);
   req.type_time    = ORDER_TIME_GTC;

   int digits = (int)SymbolInfoInteger(symbol, SYMBOL_DIGITS);
   if(type == "limit" || type == "stop")
   {
      req.action = TRADE_ACTION_PENDING;
      req.type   = (type == "limit") ? (isBuy ? ORDER_TYPE_BUY_LIMIT : ORDER_TYPE_SELL_LIMIT)
                                     : (isBuy ? ORDER_TYPE_BUY_STOP  : ORDER_TYPE_SELL_STOP);
      req.price  = NormalizeDouble(price, digits);
   }
   else
   {
      req.action = TRADE_ACTION_DEAL;
      req.type   = isBuy ? ORDER_TYPE_BUY : ORDER_TYPE_SELL;
      req.price  = NormalizeDouble(SymbolInfoDouble(symbol, isBuy ? SYMBOL_ASK : SYMBOL_BID), digits);
   }
   req.sl = NormalizeDouble(sl, digits);
   req.tp = (tp > 0) ? NormalizeDouble(tp, digits) : 0;

   ResetLastError();
   bool sent = OrderSend(req, res);
   bool ok = sent && (res.retcode == TRADE_RETCODE_DONE ||
                      res.retcode == TRADE_RETCODE_PLACED ||
                      res.retcode == TRADE_RETCODE_DONE_PARTIAL);
   ulong ticket = (res.order != 0) ? res.order : res.deal;
   Ack(id, ok,
       (ok ? "opened" : "OrderSend failed") + ", retcode " + IntegerToString(res.retcode) + " " + res.comment,
       (ticket != 0) ? IntegerToString((long)ticket) : "");
}

void ExecuteClose(const string id, const string segment)
{
   ulong ticket = (ulong)StringToInteger(JsonGetString(segment, "ticket"));
   if(ticket == 0 || !PositionSelectByTicket(ticket))
   {
      Ack(id, false, "position ticket not found: " + IntegerToString((long)ticket), "");
      return;
   }
   string symbol = PositionGetString(POSITION_SYMBOL);
   bool isBuy = (PositionGetInteger(POSITION_TYPE) == POSITION_TYPE_BUY);

   MqlTradeRequest req;
   MqlTradeResult  res;
   ZeroMemory(req);
   ZeroMemory(res);
   req.action       = TRADE_ACTION_DEAL;
   req.position     = ticket;
   req.symbol       = symbol;
   req.volume       = PositionGetDouble(POSITION_VOLUME);
   req.type         = isBuy ? ORDER_TYPE_SELL : ORDER_TYPE_BUY;
   req.price        = SymbolInfoDouble(symbol, isBuy ? SYMBOL_BID : SYMBOL_ASK);
   req.deviation    = (ulong)SlippagePoints;
   req.magic        = MagicNumber;
   req.comment      = "ChaseBridge";
   req.type_filling = FillingMode(symbol);

   ResetLastError();
   bool sent = OrderSend(req, res);
   bool ok = sent && (res.retcode == TRADE_RETCODE_DONE ||
                      res.retcode == TRADE_RETCODE_DONE_PARTIAL);
   Ack(id, ok,
       (ok ? "closed" : "close failed") + ", retcode " + IntegerToString(res.retcode) + " " + res.comment,
       IntegerToString((long)ticket));
}

ENUM_ORDER_TYPE_FILLING FillingMode(const string symbol)
{
   long mode = SymbolInfoInteger(symbol, SYMBOL_FILLING_MODE);
   if((mode & SYMBOL_FILLING_IOC) != 0) return ORDER_FILLING_IOC;
   if((mode & SYMBOL_FILLING_FOK) != 0) return ORDER_FILLING_FOK;
   return ORDER_FILLING_RETURN;
}

void Ack(const string id, const bool ok, const string message, const string ticket)
{
   string json = "{\"id\":\"" + JsonEscape(id) + "\",\"ok\":" + (ok ? "true" : "false") +
                 ",\"message\":\"" + JsonEscape(message) + "\"" +
                 ",\"ticket\":\"" + JsonEscape(ticket) + "\"}";
   string response;
   HttpRequest("POST", "/mt/ack", json, response);
}

//+------------------------------------------------------------------+
//| JSON mínimo (sin librerías)                                      |
//+------------------------------------------------------------------+
string JsonEscape(string s)
{
   StringReplace(s, "\\", "\\\\");
   StringReplace(s, "\"", "\\\"");
   StringReplace(s, "\n", " ");
   StringReplace(s, "\r", " ");
   return s;
}

string JsonGetString(const string segment, const string key)
{
   string pattern = "\"" + key + "\":\"";
   int start = StringFind(segment, pattern);
   if(start < 0) return "";
   start += StringLen(pattern);
   int end = StringFind(segment, "\"", start);
   if(end < 0) return "";
   return StringSubstr(segment, start, end - start);
}

double JsonGetDouble(const string segment, const string key)
{
   string pattern = "\"" + key + "\":";
   int start = StringFind(segment, pattern);
   if(start < 0) return 0;
   start += StringLen(pattern);
   int end = start;
   while(end < StringLen(segment))
   {
      string ch = StringSubstr(segment, end, 1);
      if(StringFind("-0123456789.eE+", ch) < 0) break;
      end++;
   }
   if(end == start) return 0;
   return StringToDouble(StringSubstr(segment, start, end - start));
}
//+------------------------------------------------------------------+
