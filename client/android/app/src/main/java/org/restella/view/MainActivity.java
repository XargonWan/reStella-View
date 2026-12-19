package org.restella.view;

import android.Manifest;
import android.app.Activity;
import android.os.Build;
import android.os.Bundle;
import android.view.WindowManager;

import org.restella.view.mobile.EbitenView;
import org.restella.view.mobile.Mobile;

public class MainActivity extends Activity {
    private EbitenView view;

    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);
        getWindow().addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON);
        if (Build.VERSION.SDK_INT >= 23) {
            requestPermissions(new String[]{
                Manifest.permission.READ_EXTERNAL_STORAGE,
                Manifest.permission.WRITE_EXTERNAL_STORAGE}, 1);
        }
        Mobile.setDataDir(getFilesDir().getAbsolutePath());
        view = new EbitenView(this);
        setContentView(view);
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
}
