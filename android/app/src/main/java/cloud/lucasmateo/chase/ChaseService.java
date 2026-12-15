package cloud.lucasmateo.chase;

import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.PendingIntent;
import android.app.Service;
import android.content.Intent;
import android.content.pm.ServiceInfo;
import android.os.Build;
import android.os.IBinder;

/**
 * Foreground service keeping Chase alive on the phone: Telegram
 * long polling + safe cron scheduler, both the real Go binary.
 * Android requires the visible notification; stopping the service
 * stops both processes.
 */
public final class ChaseService extends Service {
    private Process telegram;
    private Process scheduler;

    @Override
    public IBinder onBind(Intent intent) { return null; }

    @Override
    public int onStartCommand(Intent intent, int flags, int startId) {
        NotificationManager nm = getSystemService(NotificationManager.class);
        nm.createNotificationChannel(new NotificationChannel(
                "chase", "Chase en marcha", NotificationManager.IMPORTANCE_LOW));
        Intent open = new Intent(this, MainActivity.class);
        PendingIntent pi = PendingIntent.getActivity(this, 0, open,
                PendingIntent.FLAG_IMMUTABLE);
        Notification n = new Notification.Builder(this, "chase")
                .setContentTitle("Chase 🐶 en marcha")
                .setContentText("Telegram y cron activos en este teléfono, cuidando tokens.")
                .setSmallIcon(android.R.drawable.ic_dialog_info)
                .setContentIntent(pi)
                .setOngoing(true)
                .build();
        if (Build.VERSION.SDK_INT >= 34) {
            startForeground(1, n, ServiceInfo.FOREGROUND_SERVICE_TYPE_DATA_SYNC);
        } else {
            startForeground(1, n);
        }
        ChaseEngine engine = new ChaseEngine(this);
        try {
            if (scheduler == null || !scheduler.isAlive()) {
                scheduler = engine.startDaemon("-scheduler");
            }
            if (!engine.getSecret("telegram_token").isEmpty()
                    && (telegram == null || !telegram.isAlive())) {
                telegram = engine.startDaemon("-telegram");
            }
        } catch (Exception ignored) {
            // Log file in filesDir carries the daemon output.
        }
        return START_STICKY;
    }

    @Override
    public void onDestroy() {
        if (telegram != null) telegram.destroy();
        if (scheduler != null) scheduler.destroy();
        super.onDestroy();
    }
}
