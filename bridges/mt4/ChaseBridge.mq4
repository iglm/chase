//+------------------------------------------------------------------+
//| ChaseBridge.mq4 — puente local Chase <-> MetaTrader 4            |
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
//| 1. Copia este archivo a MQL4/Experts y compílalo en MetaEditor.  |
//| 2. En MT4: Herramientas > Opciones > Asesores Expertos >         |
//|    marca "Permitir WebRequest para las URL listadas" y añade     |
//|    exactamente la BridgeURL (http://127.0.0.1:8765).             |
//| 3. Arrastra el EA a un gráfico por cada símbolo que quieras      |
//|    reportar, pega el Token y activa "AutoTrading".               |
//| Nota: WebRequest no funciona en el Strategy Tester; usa un       |
//| gráfico en vivo o demo.                                          |
//+------------------------------------------------------------------+
#property strict
#property version "1.00"
#property description "Puente local de solo lectura (por defecto) entre Chase y MetaTrader 4"

input string BridgeURL     = "http://127.0.0.1:8765"; // URL local de Chase
input string Token         = "";                      // Token compartido con Chase (min. 16 caracteres)
input bool   ReadOnly      = true;                    // true = solo reporta, nunca ejecuta comandos
input int    PollSeconds   = 2;                       // Cada cuántos segundos enviar estado y pedir comandos
input int    CandlesToSend = 100;                     // Velas recientes del gráfico a enviar
input int    MagicNumber   = 20261215;                // Magic de las órdenes abiertas por el puente
input int    SlippagePoints = 10;                     // Desviación máxima (puntos) al ejecutar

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
   Print("ChaseBridge MT4 iniciado en ", Symbol(), " ", TimeframeStr(),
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
   string json = "{";
   json += "\"platform\":\"mt4\",";
   json += "\"account\":" + IntegerToString(AccountNumber()) + ",";
   json += "\"balance\":" + DoubleToString(AccountBalance(), 2) + ",";
   json += "\"equity\":" + DoubleToString(AccountEquity(), 2) + ",";
   json += "\"currency\":\"" + JsonEscape(AccountCurrency()) + "\",";
   json += "\"symbol\":\"" + JsonEscape(Symbol()) + "\",";
   json += "\"timeframe\":\"" + TimeframeStr() + "\",";
   json += "\"tick\":{\"bid\":" + DoubleToString(Bid, Digits) +
           ",\"ask\":" + DoubleToString(Ask, Digits) +
           ",\"time\":" + IntegerToString((long)TimeCurrent()) + "},";

   json += "\"candles\":[";
   int bars = MathMin(CandlesToSend, iBars(Symbol(), Period()));
   bool first = true;
   for(int shift = bars - 1; shift >= 0; shift--)   // cronológico: vieja -> nueva
   {
      if(!first) json += ",";
      first = false;
      json += "{\"time\":" + IntegerToString((long)iTime(Symbol(), Period(), shift)) +
              ",\"open\":" + DoubleToString(iOpen(Symbol(), Period(), shift), Digits) +
              ",\"high\":" + DoubleToString(iHigh(Symbol(), Period(), shift), Digits) +
              ",\"low\":" + DoubleToString(iLow(Symbol(), Period(), shift), Digits) +
              ",\"close\":" + DoubleToString(iClose(Symbol(), Period(), shift), Digits) +
              ",\"volume\":" + IntegerToString(iVolume(Symbol(), Period(), shift)) + "}";
   }
   json += "],";

   json += "\"positions\":[";
   first = true;
   for(int i = OrdersTotal() - 1; i >= 0; i--)
   {
      if(!OrderSelect(i, SELECT_BY_POS, MODE_TRADES)) continue;
      if(OrderSymbol() != Symbol()) continue;
      if(OrderType() != OP_BUY && OrderType() != OP_SELL) continue;
      if(!first) json += ",";
      first = false;
      json += "{\"ticket\":" + IntegerToString(OrderTicket()) +
              ",\"symbol\":\"" + JsonEscape(OrderSymbol()) + "\"" +
              ",\"side\":\"" + (OrderType() == OP_BUY ? "buy" : "sell") + "\"" +
              ",\"price\":" + DoubleToString(OrderOpenPrice(), Digits) +
              ",\"quantity\":" + DoubleToString(OrderLots(), 2) +
              ",\"time\":" + IntegerToString((long)OrderOpenTime()) + "}";
   }
   json += "]}";

   string response;
   HttpRequest("POST", "/mt/state", json, response);
}

string TimeframeStr()
{
   switch(Period())
   {
      case PERIOD_M1:  return "M1";
      case PERIOD_M5:  return "M5";
      case PERIOD_M15: return "M15";
      case PERIOD_M30: return "M30";
      case PERIOD_H1:  return "H1";
      case PERIOD_H4:  return "H4";
      case PERIOD_D1:  return "D1";
      case PERIOD_W1:  return "W1";
      case PERIOD_MN1: return "MN1";
   }
   return IntegerToString(Period());
}

//+------------------------------------------------------------------+
//| Comandos Chase -> EA                                             |
//+------------------------------------------------------------------+
void PollCommands()
{
   string response;
   if(!HttpRequest("GET", "/mt/commands?platform=mt4", "", response))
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
   int cmd;
   if(type == "limit")      cmd = isBuy ? OP_BUYLIMIT : OP_SELLLIMIT;
   else if(type == "stop")  cmd = isBuy ? OP_BUYSTOP  : OP_SELLSTOP;
   else                     cmd = isBuy ? OP_BUY      : OP_SELL;

   int digits = (int)MarketInfo(symbol, MODE_DIGITS);
   if(cmd == OP_BUY)       price = MarketInfo(symbol, MODE_ASK);
   else if(cmd == OP_SELL) price = MarketInfo(symbol, MODE_BID);
   price = NormalizeDouble(price, digits);
   sl = NormalizeDouble(sl, digits);
   tp = (tp > 0) ? NormalizeDouble(tp, digits) : 0;

   RefreshRates();
   ResetLastError();
   int ticket = OrderSend(symbol, cmd, lots, price, SlippagePoints, sl, tp,
                          "ChaseBridge", MagicNumber, 0, clrNONE);
   if(ticket < 0)
      Ack(id, false, "OrderSend failed, error " + IntegerToString(GetLastError()), "");
   else
      Ack(id, true, "opened", IntegerToString(ticket));
}

void ExecuteClose(const string id, const string segment)
{
   int ticket = (int)StrToInteger(JsonGetString(segment, "ticket"));
   if(ticket <= 0 || !OrderSelect(ticket, SELECT_BY_TICKET))
   {
      Ack(id, false, "position ticket not found: " + IntegerToString(ticket), "");
      return;
   }
   if(OrderCloseTime() > 0)
   {
      Ack(id, true, "already closed", IntegerToString(ticket));
      return;
   }
   double price = (OrderType() == OP_BUY) ? MarketInfo(OrderSymbol(), MODE_BID)
                                          : MarketInfo(OrderSymbol(), MODE_ASK);
   RefreshRates();
   ResetLastError();
   bool ok = OrderClose(ticket, OrderLots(), price, SlippagePoints, clrNONE);
   if(ok)
      Ack(id, true, "closed", IntegerToString(ticket));
   else
      Ack(id, false, "OrderClose failed, error " + IntegerToString(GetLastError()), IntegerToString(ticket));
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
   return StrToDouble(StringSubstr(segment, start, end - start));
}
//+------------------------------------------------------------------+
