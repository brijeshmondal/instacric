import 'package:flutter/material.dart';
import 'package:provider/provider.dart';
import 'package:instacric/screens/home_screen.dart';
import 'package:instacric/services/cricket_service.dart';

void main() {
  runApp(const InstaCricApp());
}

class InstaCricApp extends StatelessWidget {
  const InstaCricApp({super.key});

  @override
  Widget build(BuildContext context) {
    return MultiProvider(
      providers: [
        Provider<CricketService>(
          create: (_) => CricketService(),
        ),
      ],
      child: MaterialApp(
        title: 'InstaCric',
        theme: ThemeData(
          colorScheme: ColorScheme.fromSeed(
            seedColor: const Color(0xFF1B5E20),
            primary: const Color(0xFF1B5E20),
            secondary: const Color(0xFF4CAF50),
          ),
          useMaterial3: true,
          appBarTheme: const AppBarTheme(
            backgroundColor: Color(0xFF1B5E20),
            foregroundColor: Colors.white,
            elevation: 2,
          ),
          cardTheme: CardTheme(
            elevation: 4,
            shape: RoundedRectangleBorder(
              borderRadius: BorderRadius.circular(12),
            ),
          ),
        ),
        home: const HomeScreen(),
        debugShowCheckedModeBanner: false,
      ),
    );
  }
}
