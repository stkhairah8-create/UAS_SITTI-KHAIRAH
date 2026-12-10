import 'package:flutter/material.dart';

void main() {
  runApp(const CalculatorApp());
}

class CalculatorApp extends StatelessWidget {
  const CalculatorApp({super.key});

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      debugShowCheckedModeBanner: false,
      title: 'Kalkulator',
      theme: ThemeData.dark(),
      home: const CalculatorPage(),
    );
  }
}

class CalculatorPage extends StatefulWidget {
  const CalculatorPage({super.key});

  @override
  State<CalculatorPage> createState() => _CalculatorPageState();
}

class _CalculatorPageState extends State<CalculatorPage> {
  String display = '0';
  double firstNumber = 0;
  String operation = '';
  bool waitingForSecondNumber = false;

  void inputNumber(String number) {
    setState(() {
      if (waitingForSecondNumber) {
        display = number == '.' ? '0.' : number;
        waitingForSecondNumber = false;
      } else if (number == '.') {
        if (!display.contains('.')) {
          display += '.';
        }
      } else {
        display = display == '0' ? number : display + number;
      }
    });
  }

  void selectOperation(String op) {
    setState(() {
      if (operation.isNotEmpty && !waitingForSecondNumber) {
        calculate();
      }

      firstNumber = double.tryParse(display) ?? 0;
      operation = op;
      waitingForSecondNumber = true;
    });
  }

  void calculate() {
    double secondNumber = double.tryParse(display) ?? 0;
    double result = 0;

    switch (operation) {
      case '+':
        result = firstNumber + secondNumber;
        break;
      case '-':
        result = firstNumber - secondNumber;
        break;
      case '×':
        result = firstNumber * secondNumber;
        break;
      case '÷':
        if (secondNumber == 0) {
          display = 'Tidak bisa dibagi 0';
          operation = '';
          waitingForSecondNumber = true;
          return;
        }
        result = firstNumber / secondNumber;
        break;
    }

    display = formatResult(result);
    operation = '';
    waitingForSecondNumber = true;
  }

  String formatResult(double value) {
    if (!value.isFinite) return 'Error';

    if (value == value.roundToDouble()) {
      return value.toInt().toString();
    }

    return value.toString();
  }

  void clearDisplay() {
    setState(() {
      display = '0';
      firstNumber = 0;
      operation = '';
      waitingForSecondNumber = false;
    });
  }

  void deleteNumber() {
    setState(() {
      if (display.length > 1) {
        display = display.substring(0, display.length - 1);
      } else {
        display = '0';
      }
    });
  }

  void percentage() {
    setState(() {
      double number = double.tryParse(display) ?? 0;
      display = formatResult(number / 100);
    });
  }

  void changeSign() {
    setState(() {
      double number = double.tryParse(display) ?? 0;
      display = formatResult(-number);
    });
  }

  Widget calculatorButton(
    String text, {
    Color color = const Color(0xFF303030),
    Color textColor = Colors.white,
    int flex = 1,
    VoidCallback? onTap,
  }) {
    return Expanded(
      flex: flex,
      child: Padding(
        padding: const EdgeInsets.all(6),
        child: SizedBox(
          height: 75,
          child: ElevatedButton(
            style: ElevatedButton.styleFrom(
              backgroundColor: color,
              foregroundColor: textColor,
              shape: RoundedRectangleBorder(
                borderRadius: BorderRadius.circular(20),
              ),
              elevation: 2,
            ),
            onPressed: onTap,
            child: Text(
              text,
              style: const TextStyle(fontSize: 25, fontWeight: FontWeight.w600),
            ),
          ),
        ),
      ),
    );
  }

  Widget buttonRow(List<Widget> buttons) {
    return Expanded(child: Row(children: buttons));
  }

  @override
  Widget build(BuildContext context) {
    const orange = Color.fromARGB(255, 0, 255, 234);
    const lightGrey = Color.fromARGB(255, 230, 170, 177);


    return Scaffold(
      backgroundColor: const Color(0xFF171717),
      body: SafeArea(
        child: Center(
          child: ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 450),
            child: Padding(
              padding: const EdgeInsets.all(16),
              child: Column(
                children: [
                  const SizedBox(height: 20),

                  const Align(
                    alignment: Alignment.centerLeft,
                    child: Text(
                      'MY KALKULATOR' +
                      '\n' + 
                      'AIRA : D0426007',
                      style: TextStyle(
                        color: Colors.white54,
                        fontSize: 18,
                        letterSpacing: 3,
                        fontWeight: FontWeight.bold,
                      ),
                    ),
                  ),

                  const Spacer(),

                  Container(
                    width: double.infinity,
                    padding: const EdgeInsets.all(20),
                    alignment: Alignment.centerRight,
                    child: FittedBox(
                      fit: BoxFit.scaleDown,
                      child: Text(
                        display,
                        style: const TextStyle(
                          fontSize: 65,
                          fontWeight: FontWeight.w300,
                          color: Colors.white,
                        ),
                      ),
                    ),
                  ),

                  const SizedBox(height: 20),

                  buttonRow([
                    calculatorButton(
                      'AC',
                      color: lightGrey,
                      textColor: Colors.black,
                      onTap: clearDisplay,
                    ),
                    calculatorButton(
                      'DEL',
                      color: lightGrey,
                      textColor: Colors.black,
                      onTap: deleteNumber,
                    ),
                    calculatorButton(
                      '%',
                      color: lightGrey,
                      textColor: Colors.black,
                      onTap: percentage,
                    ),
                    calculatorButton(
                      '÷',
                      color: orange,
                      onTap: () => selectOperation('÷'),
                    ),
                  ]),

                  buttonRow([
                    calculatorButton('7', onTap: () => inputNumber('7')),
                    calculatorButton('8', onTap: () => inputNumber('8')),
                    calculatorButton('9', onTap: () => inputNumber('9')),
                    calculatorButton(
                      '×',
                      color: orange,
                      onTap: () => selectOperation('×'),
                    ),
                  ]),

                  buttonRow([
                    calculatorButton('4', onTap: () => inputNumber('4')),
                    calculatorButton('5', onTap: () => inputNumber('5')),
                    calculatorButton('6', onTap: () => inputNumber('6')),
                    calculatorButton(
                      '-',
                      color: orange,
                      onTap: () => selectOperation('-'),
                    ),
                  ]),

                  buttonRow([
                    calculatorButton('1', onTap: () => inputNumber('1')),
                    calculatorButton('2', onTap: () => inputNumber('2')),
                    calculatorButton('3', onTap: () => inputNumber('3')),
                    calculatorButton(
                      '+',
                      color: orange,
                      onTap: () => selectOperation('+'),
                    ),
                  ]),

                  buttonRow([
                    calculatorButton('+/-', onTap: changeSign),
                    calculatorButton(
                      '0',
                      flex: 1,
                      onTap: () => inputNumber('0'),
                    ),
                    calculatorButton('.', onTap: () => inputNumber('.')),
                    calculatorButton(
                      '=',
                      color: orange,
                      onTap: () {
                        if (operation.isNotEmpty && !waitingForSecondNumber) {
                          setState(() {
                            calculate();
                          });
                        }
                      },
                    ),
                  ]),

                  const SizedBox(height: 15),
                ],
              ),
            ),
          ),
        ),
      ),
    );
  }
}
