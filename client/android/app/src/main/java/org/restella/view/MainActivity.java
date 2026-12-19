package org.restella.view;

import android.Manifest;
import android.app.Activity;
import android.app.PendingIntent;
import android.content.BroadcastReceiver;
import android.content.Context;
import android.content.Intent;
import android.content.IntentFilter;
import android.content.pm.PackageInstaller;
import android.os.Build;
import android.os.Bundle;
import android.os.Environment;
import android.view.WindowManager;

import org.restella.view.mobile.EbitenView;
import org.restella.view.mobile.Mobile;
import org.restella.view.mobile.Platform;

import java.io.File;
import java.io.FileInputStream;
import java.io.InputStream;
import java.io.OutputStream;
import java.util.LinkedHashSet;
import java.util.Set;

public class MainActivity extends Activity implements Platform {
    private static final String INSTALL_ACTION = "org.restella.view.INSTALL_RESULT";
    private EbitenView view;

    private final BroadcastReceiver installResult = new BroadcastReceiver() {
        @Override
        public void onReceive(Context context, Intent intent) {
            int status = intent.getIntExtra(PackageInstaller.EXTRA_STATUS, PackageInstaller.STATUS_FAILURE);
            if (status == PackageInstaller.STATUS_PENDING_USER_ACTION) {
                Intent confirm = intent.getParcelableExtra(Intent.EXTRA_INTENT);
                if (confirm != null) startActivity(confirm);
            }
        }
    };

    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);
        getWindow().addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON);
        if (Build.VERSION.SDK_INT >= 23) {
            requestPermissions(new String[]{
                Manifest.permission.READ_EXTERNAL_STORAGE,
                Manifest.permission.WRITE_EXTERNAL_STORAGE}, 1);
        }
        registerReceiver(installResult, new IntentFilter(INSTALL_ACTION));
        Mobile.setPlatform(this);
        Mobile.setDataDir(getFilesDir().getAbsolutePath());
        view = new EbitenView(this);
        setContentView(view);
    }

    @Override
    protected void onDestroy() {
        super.onDestroy();
        try { unregisterReceiver(installResult); } catch (Exception ignored) { }
    }

    @Override
    protected void onPause() {
        super.onPause();
        if (view != null) view.suspendGame();
    }

    @Override
    protected void onResume() {
        super.onResume();
        if (view != null) view.resumeGame();
    }

    /** Internal memory and every SD card / USB volume, as "label|path" lines. */
    @Override
    public String storageRoots() {
        StringBuilder sb = new StringBuilder();
        File internal = Environment.getExternalStorageDirectory();
        sb.append("Internal memory|").append(internal.getAbsolutePath()).append('\n');
        Set<String> seen = new LinkedHashSet<>();
        seen.add(internal.getAbsolutePath());
        File[] dirs = getExternalFilesDirs(null);
        if (dirs != null) {
            for (File d : dirs) {
                if (d == null) continue;
                String p = d.getAbsolutePath();
                int i = p.indexOf("/Android/data");
                if (i <= 0) continue;
                String root = p.substring(0, i);
                if (seen.add(root)) sb.append("SD card / USB (").append(new File(root).getName()).append(")|").append(root).append('\n');
            }
        }
        return sb.toString();
    }

    /** Streams the APK into a PackageInstaller session; the system then asks the user to confirm. */
    @Override
    public String installAPK(String path) {
        try {
            File f = new File(path);
            PackageInstaller pi = getPackageManager().getPackageInstaller();
            PackageInstaller.SessionParams params = new PackageInstaller.SessionParams(PackageInstaller.SessionParams.MODE_FULL_INSTALL);
            int id = pi.createSession(params);
            try (PackageInstaller.Session s = pi.openSession(id)) {
                try (OutputStream out = s.openWrite("restella.apk", 0, f.length()); InputStream in = new FileInputStream(f)) {
                    byte[] buf = new byte[64 * 1024];
                    int n;
                    while ((n = in.read(buf)) > 0) out.write(buf, 0, n);
                    s.fsync(out);
                }
                Intent intent = new Intent(INSTALL_ACTION).setPackage(getPackageName());
                int flags = PendingIntent.FLAG_UPDATE_CURRENT | (Build.VERSION.SDK_INT >= 31 ? PendingIntent.FLAG_MUTABLE : 0);
                s.commit(PendingIntent.getBroadcast(this, id, intent, flags).getIntentSender());
            }
            return "";
        } catch (Exception e) {
            return String.valueOf(e.getMessage());
        }
    }
}
