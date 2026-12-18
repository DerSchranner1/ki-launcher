package io.github.hiaselabs.kizentrale;

import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.PendingIntent;
import android.app.Service;
import android.content.Context;
import android.content.Intent;
import android.content.pm.ServiceInfo;
import android.net.ConnectivityManager;
import android.net.LinkProperties;
import android.net.Network;
import android.os.Build;
import android.os.IBinder;
import android.os.PowerManager;

import java.io.File;
import java.io.FileOutputStream;
import java.io.InputStream;
import java.net.InetAddress;
import java.security.SecureRandom;
import java.util.ArrayList;
import java.util.List;
import java.util.Map;

/**
 * Hält das Backend der KI-Zentrale (Go) am Laufen. Es liegt als libkizentrale.so im
 * Bibliotheksordner der App und startet bei Bedarf llama-server (libllamaserver.so).
 */
public class BackendService extends Service {
    static final int PORT = 7777;
    static final String STOP = "io.github.hiaselabs.kizentrale.STOP";
    private static final String CHANNEL = "laufend";

    private static Process proc;
    private PowerManager.WakeLock lock;

    /** Geheimnis dieser Installation: Nur die eigene Oberfläche darf das Backend auf 127.0.0.1 ansprechen, andere Apps nicht. */
    static String localToken(Context c) {
        android.content.SharedPreferences p = c.getSharedPreferences("kiz", Context.MODE_PRIVATE);
        String t = p.getString("local", null);
        if (t == null || t.length() < 32) {
            byte[] b = new byte[24];
            new SecureRandom().nextBytes(b);
            StringBuilder sb = new StringBuilder();
            for (byte x : b) sb.append(String.format("%02x", x));
            t = sb.toString();
            p.edit().putString("local", t).commit();
        }
        return t;
    }

    static boolean running() {
        if (proc == null) return false;
        try {
            proc.exitValue();
            return false;
        } catch (IllegalThreadStateException e) {
            return true;
        }
    }

    @Override
    public void onCreate() {
        super.onCreate();
        NotificationManager nm = getSystemService(NotificationManager.class);
        NotificationChannel ch = new NotificationChannel(CHANNEL, getString(R.string.channel), NotificationManager.IMPORTANCE_LOW);
        nm.createNotificationChannel(ch);
    }

    private Notification notification() {
        Intent open = new Intent(this, MainActivity.class).setFlags(Intent.FLAG_ACTIVITY_SINGLE_TOP);
        PendingIntent pi = PendingIntent.getActivity(this, 0, open, PendingIntent.FLAG_IMMUTABLE);
        PendingIntent stop = PendingIntent.getService(this, 1, new Intent(this, BackendService.class).setAction(STOP), PendingIntent.FLAG_IMMUTABLE);
        return new Notification.Builder(this, CHANNEL)
                .setSmallIcon(R.drawable.ic_stat)
                .setContentTitle(getString(R.string.app_name))
                .setContentText(getString(R.string.running))
                .setContentIntent(pi)
                .setOngoing(true)
                .addAction(new Notification.Action.Builder((android.graphics.drawable.Icon) null, getString(R.string.stop), stop).build())
                .build();
    }

    @Override
    public int onStartCommand(Intent intent, int flags, int startId) {
        if (intent != null && STOP.equals(intent.getAction())) {
            stopEverything();
            return START_NOT_STICKY;
        }
        if (Build.VERSION.SDK_INT >= 34) {
            startForeground(1, notification(), ServiceInfo.FOREGROUND_SERVICE_TYPE_SPECIAL_USE);
        } else {
            startForeground(1, notification());
        }
        if (lock == null) {
            PowerManager pm = getSystemService(PowerManager.class);
            lock = pm.newWakeLock(PowerManager.PARTIAL_WAKE_LOCK, "kizentrale:backend");
            lock.acquire();
        }
        if (!running()) {
            try {
                start();
            } catch (Exception e) {
                writeLog("Start fehlgeschlagen: " + e);
            }
        }
        return START_STICKY;
    }

    private void start() throws Exception {
        String lib = getApplicationInfo().nativeLibraryDir;
        File data = getFilesDir();
        List<String> cmd = new ArrayList<>();
        cmd.add(lib + "/libkizentrale.so");
        cmd.add("--no-browser");
        cmd.add("--port");
        cmd.add(String.valueOf(PORT));
        cmd.add("--data");
        cmd.add(data.getAbsolutePath());
        cmd.add("--llama");
        cmd.add(lib + "/libllamaserver.so");
        cmd.add("--kiwix");
        cmd.add(lib + "/libkiwixserve.so");
        ProcessBuilder pb = new ProcessBuilder(cmd);
        pb.directory(data);
        pb.redirectErrorStream(true);
        Map<String, String> env = pb.environment();
        env.put("HOME", data.getAbsolutePath());
        env.put("TMPDIR", getCacheDir().getAbsolutePath());
        env.put("LD_LIBRARY_PATH", lib);
        env.put("KIZ_DEVICE", Build.MANUFACTURER + " " + Build.MODEL);
        if (Build.VERSION.SDK_INT >= 31) env.put("KIZ_SOC", Build.SOC_MANUFACTURER + " " + Build.SOC_MODEL);
        else env.put("KIZ_SOC", Build.HARDWARE);
        env.put("KIZ_DNS", dnsServers());
        env.put("KIZ_LOCAL_TOKEN", localToken(this));
        proc = pb.start();
        final Process p = proc;
        Thread t = new Thread(() -> drain(p.getInputStream()), "backend-log");
        t.setDaemon(true);
        t.start();
    }

    private String dnsServers() {
        StringBuilder sb = new StringBuilder();
        try {
            ConnectivityManager cm = (ConnectivityManager) getSystemService(Context.CONNECTIVITY_SERVICE);
            Network n = cm.getActiveNetwork();
            LinkProperties lp = n == null ? null : cm.getLinkProperties(n);
            if (lp != null) for (InetAddress a : lp.getDnsServers()) {
                if (sb.length() > 0) sb.append(',');
                sb.append(a.getHostAddress());
            }
        } catch (Exception ignored) {
        }
        return sb.toString();
    }

    /** Ausgabe des Backends lesen, sonst blockiert es, wenn der Puffer voll ist. Die letzten Zeilen landen in backend.log. */
    private void drain(InputStream in) {
        File f = new File(getFilesDir(), "backend.log");
        byte[] buf = new byte[8192];
        try (FileOutputStream out = new FileOutputStream(f, false)) {
            long written = 0;
            int n;
            while ((n = in.read(buf)) > 0) {
                if (written < 2_000_000) {
                    out.write(buf, 0, n);
                    written += n;
                }
            }
        } catch (Exception ignored) {
        }
    }

    private void writeLog(String s) {
        try (FileOutputStream out = new FileOutputStream(new File(getFilesDir(), "backend.log"), true)) {
            out.write((s + "\n").getBytes("UTF-8"));
        } catch (Exception ignored) {
        }
    }

    private void stopEverything() {
        if (proc != null) {
            proc.destroy();
            proc = null;
        }
        if (lock != null && lock.isHeld()) lock.release();
        lock = null;
        stopForeground(STOP_FOREGROUND_REMOVE);
        stopSelf();
        sendBroadcast(new Intent(MainActivity.FINISH).setPackage(getPackageName()));
    }

    @Override
    public void onDestroy() {
        if (proc != null) {
            proc.destroy();
            proc = null;
        }
        if (lock != null && lock.isHeld()) lock.release();
        super.onDestroy();
    }

    @Override
    public IBinder onBind(Intent intent) {
        return null;
    }
}
