package org.restella.view;

import android.Manifest;
import android.app.Activity;
import android.app.PendingIntent;
import android.content.ClipData;
import android.content.ClipboardManager;
import android.content.BroadcastReceiver;
import android.content.Context;
import android.content.Intent;
import android.content.IntentFilter;
import android.content.pm.PackageInstaller;
import android.os.Build;
import android.os.Bundle;
import android.net.Uri;
import android.os.Environment;
import android.provider.DocumentsContract;
import android.provider.OpenableColumns;
import android.database.Cursor;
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
import java.util.concurrent.CountDownLatch;
import java.util.concurrent.TimeUnit;

public class MainActivity extends Activity implements Platform {
    private static final String INSTALL_ACTION = "org.restella.view.INSTALL_RESULT";
    private static final int REQ_PICK_FOLDER = 4101;
    private static final int REQ_PICK_FILE = 4102;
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

    /** Reads the clipboard text on the UI thread (Android 10+ only lets the focused app read it); waits up to 2 s. */
    @Override
    public String readClipboard() {
        final String[] out = {""};
        final CountDownLatch done = new CountDownLatch(1);
        runOnUiThread(() -> {
            try {
                ClipboardManager cm = (ClipboardManager) getSystemService(Context.CLIPBOARD_SERVICE);
                ClipData clip = cm == null ? null : cm.getPrimaryClip();
                if (clip != null && clip.getItemCount() > 0) {
                    CharSequence t = clip.getItemAt(0).coerceToText(this);
                    if (t != null) out[0] = t.toString();
                }
            } catch (Exception e) {
                out[0] = "";
            } finally {
                done.countDown();
            }
        });
        try {
            done.await(2, TimeUnit.SECONDS);
        } catch (InterruptedException e) {
            Thread.currentThread().interrupt();
        }
        return out[0];
    }

    /** Opens the system chooser (Storage Access Framework). The answer arrives in onActivityResult. */
    @Override
    public String startPick(long kind, String title, String exts) {
        try {
            final boolean folder = kind == 0;
            Intent i = new Intent(folder ? Intent.ACTION_OPEN_DOCUMENT_TREE : Intent.ACTION_OPEN_DOCUMENT);
            if (!folder) {
                i.addCategory(Intent.CATEGORY_OPENABLE);
                i.setType("*/*");
            }
            i.putExtra("android.provider.extra.SHOW_ADVANCED", true);
            final Intent chooser = i;
            runOnUiThread(() -> {
                try {
                    startActivityForResult(chooser, folder ? REQ_PICK_FOLDER : REQ_PICK_FILE);
                } catch (Exception e) {
                    Mobile.deliverPick("", String.valueOf(e.getMessage()));
                }
            });
            return "";
        } catch (Exception e) {
            return String.valueOf(e.getMessage());
        }
    }

    @Override
    protected void onActivityResult(int req, int result, Intent data) {
        super.onActivityResult(req, result, data);
        if (req != REQ_PICK_FOLDER && req != REQ_PICK_FILE) return;
        if (result != RESULT_OK || data == null || data.getData() == null) {
            Mobile.deliverPick("", "");
            return;
        }
        final Uri uri = data.getData();
        // Copying a file can take a moment; never on the UI thread.
        new Thread(() -> {
            try {
                if (req == REQ_PICK_FOLDER) {
                    String path = treeToPath(uri);
                    if (path == null) {
                        Mobile.deliverPick("", "That location has no plain folder path. Pick a folder on internal memory or an SD card.");
                    } else {
                        Mobile.deliverPick(path, "");
                    }
                } else {
                    Mobile.deliverPick(copyToCache(uri), "");
                }
            } catch (Exception e) {
                Mobile.deliverPick("", String.valueOf(e.getMessage()));
            }
        }).start();
    }

    /** "primary:Roms/BS" -> /storage/emulated/0/Roms/BS; "1A2B-3C4D:Roms" -> /storage/1A2B-3C4D/Roms. */
    private String treeToPath(Uri tree) {
        String id = DocumentsContract.getTreeDocumentId(tree);
        int c = id.indexOf(':');
        if (c < 0) return null;
        String vol = id.substring(0, c), rel = id.substring(c + 1);
        File base = vol.equals("primary") ? Environment.getExternalStorageDirectory() : new File("/storage/" + vol);
        File f = rel.isEmpty() ? base : new File(base, rel);
        return f.isDirectory() ? f.getAbsolutePath() : null;
    }

    /** A chosen file has no path of its own (it may live in any provider): it is copied under the app's folder. */
    private String copyToCache(Uri uri) throws Exception {
        String name = "picked.bin";
        try (Cursor q = getContentResolver().query(uri, null, null, null, null)) {
            if (q != null && q.moveToFirst()) {
                int ix = q.getColumnIndex(OpenableColumns.DISPLAY_NAME);
                if (ix >= 0 && q.getString(ix) != null) name = new File(q.getString(ix)).getName();
            }
        }
        File dir = new File(getFilesDir(), "picked");
        if (!dir.isDirectory() && !dir.mkdirs()) throw new Exception("cannot create " + dir);
        File out = new File(dir, name);
        try (InputStream in = getContentResolver().openInputStream(uri); OutputStream o = new java.io.FileOutputStream(out)) {
            if (in == null) throw new Exception("cannot open the chosen file");
            byte[] buf = new byte[64 * 1024];
            int n;
            while ((n = in.read(buf)) > 0) o.write(buf, 0, n);
        }
        return out.getAbsolutePath();
    }
}
