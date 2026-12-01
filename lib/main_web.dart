import 'package:flutter/widgets.dart';
import 'package:intl/date_symbol_data_local.dart';

import 'main.dart';

Future<void> main() async {
  WidgetsFlutterBinding.ensureInitialized();
  await initializeDateFormatting();
  runApp(const YesPlayMusic());
}
