// rea decompile_all
// name: main.run
// address: 0x6d13e0
// body: available
// range: 0x6d13e0-0x6d1cdb inclusive
// range: 0x6d1ce0-0x6d211e inclusive
// range: 0x6d213e-0x6d241d inclusive
// range: 0x6d2420-0x6d2629 inclusive
// non_contiguous: true
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


void main_run(error ~r0)

{
  char *~r0_00;
  undefined8 *puVar1;
  func__ **~r0_01;
  os_file *poVar2;
  code *pcVar3;
  char extraout_AL;
  char extraout_AL_00;
  undefined8 extraout_RAX;
  undefined8 extraout_RAX_00;
  undefined8 extraout_RAX_01;
  undefined8 extraout_RAX_02;
  undefined8 extraout_RAX_03;
  undefined8 *extraout_RAX_04;
  undefined8 *extraout_RAX_05;
  undefined8 extraout_RAX_06;
  undefined8 extraout_RAX_07;
  int extraout_RAX_08;
  undefined8 extraout_RAX_09;
  main_Policy *outbound;
  undefined8 extraout_RAX_10;
  undefined8 extraout_RAX_11;
  main_Router *r;
  int extraout_RAX_12;
  int extraout_RAX_13;
  int extraout_RAX_14;
  undefined8 uVar4;
  undefined8 extraout_RAX_15;
  undefined8 extraout_RAX_16;
  runtime_funcval *extraout_RAX_17;
  runtime_funcval *extraout_RAX_18;
  undefined8 extraout_RAX_19;
  runtime_funcval *extraout_RAX_20;
  runtime_funcval *extraout_RAX_21;
  chan<__os_Signal c;
  undefined8 *extraout_RAX_22;
  undefined8 extraout_RAX_23;
  undefined8 extraout_RAX_24;
  undefined8 *extraout_RAX_25;
  undefined8 *extraout_RAX_26;
  undefined8 *extraout_RAX_27;
  int extraout_RAX_28;
  undefined8 extraout_RAX_29;
  runtime_funcval *extraout_RAX_30;
  runtime_funcval *extraout_RAX_31;
  runtime_funcval *prVar5;
  undefined8 *extraout_RAX_32;
  int extraout_RAX_33;
  undefined8 *extraout_RAX_34;
  undefined8 *extraout_RAX_35;
  undefined8 *puVar6;
  undefined8 extraout_RCX;
  undefined8 extraout_RCX_00;
  undefined8 extraout_RCX_01;
  undefined8 extraout_RCX_02;
  undefined **~r0_02;
  undefined8 extraout_RCX_03;
  int extraout_RCX_04;
  runtime_hchan *~r0_03;
  runtime_hchan *~r0_04;
  undefined8 *puVar7;
  undefined8 extraout_RCX_05;
  runtime_hchan *extraout_RCX_06;
  runtime_hchan *extraout_RCX_07;
  runtime_hchan *~r0_05;
  uintptr uVar8;
  undefined8 *puVar9;
  uintptr uVar10;
  undefined8 extraout_RBX;
  int extraout_RBX_00;
  int extraout_RBX_01;
  int extraout_RBX_02;
  int extraout_RBX_03;
  undefined8 extraout_RBX_04;
  int iVar11;
  undefined8 extraout_RBX_05;
  undefined8 extraout_RBX_06;
  undefined8 extraout_RBX_07;
  int extraout_RBX_08;
  undefined8 extraout_RBX_09;
  uintptr uVar12;
  undefined8 extraout_RBX_10;
  undefined8 extraout_RBX_11;
  undefined8 extraout_RBX_12;
  time_Timer *~r0_06;
  undefined1 *unaff_RBP;
  undefined1 *puVar13;
  sdword sVar14;
  bool ~r0_07;
  void *~r0_08;
  void *~r0_09;
  void *~r0_10;
  void *~r0_11;
  void *~r0_12;
  void *~r0_13;
  void *~r0_14;
  void *~r0_15;
  int extraout_R9;
  int extraout_R9_00;
  int ~r0_16;
  bool ~r1;
  undefined8 extraout_R10;
  undefined8 extraout_R10_00;
  uintptr *extraout_R11;
  uintptr *extraout_R11_00;
  uintptr *extraout_R11_01;
  int unaff_R14;
  undefined8 in_XMM15_Qa;
  undefined8 in_XMM15_Qb;
  uintptr router_itab;
  uintptr listener_itab;
  uintptr err_itab_1;
  uintptr err_itab;
  error ~r0_local;
  uint8 *router_data;
  uint8 *listener_data;
  uint8 *err_data_1;
  uint8 *err_data;
  
  do {
                    /* Unresolved local var: main.GoConfig c@[???]
                       Unresolved local var: main.Policy * inbound@[???]
                       Unresolved local var: chan_error served@[???]
                       Unresolved local var: main.NativeServer * server@[???]
                       Unresolved local var: chan_os.Signal signals@[???]
                       Unresolved local var: func() * * stopProfile@[???]
                       Unresolved local var: string * config@[???]
                       Unresolved local var: int * fd@[???]
                       Unresolved local var: os.File * tun@[???]
                       Unresolved local var: string * status@[???]
                       Unresolved local var: main.Policy * outbound@[???]
                       Unresolved local var: string * profile@[???]
                       Unresolved local var: bool * check@[???]
                       Unresolved local var: error err@[???]
                       Unresolved local var: main.packetRouter router@[???]
                       Unresolved local var: net.Listener listener@[???] */
    puVar13 = unaff_RBP;
    if (*(undefined1 **)(unaff_R14 + 0x10) < (undefined1 *)((int)register0x00000020 + -0x688)) {
      puVar13 = (undefined1 *)((int)register0x00000020 + -8);
      *(undefined1 **)((int)register0x00000020 + -8) = unaff_RBP;
      *(undefined8 *)((int)register0x00000020 + -0x470) = in_XMM15_Qa;
      *(undefined8 *)((int)register0x00000020 + -0x468) = in_XMM15_Qb;
      *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d1430;
      flag___FlagSet__String
                (flag_CommandLine,*(string *)((int)register0x00000020 + -0x708),
                 *(string *)((int)register0x00000020 + -0x6f8),
                 *(string *)((int)register0x00000020 + -0x6e8),(string *)0x75b636);
      *(undefined8 *)((int)register0x00000020 + -0x478) = extraout_RAX;
      *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d1465;
      flag___FlagSet__Int(flag_CommandLine,*(string *)((int)register0x00000020 + -0x708),0x75b63c,
                          *(string *)((int)register0x00000020 + -0x6f8),(int *)0x6);
      *(undefined8 *)((int)register0x00000020 + -0x480) = extraout_RAX_00;
      *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d1497;
      flag___FlagSet__String
                (flag_CommandLine,*(string *)((int)register0x00000020 + -0x708),
                 *(string *)((int)register0x00000020 + -0x6f8),
                 *(string *)((int)register0x00000020 + -0x6e8),(string *)&DAT_0075cd21);
      *(undefined8 *)((int)register0x00000020 + -0x488) = extraout_RAX_01;
      *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d14c9;
      flag___FlagSet__String
                (flag_CommandLine,*(string *)((int)register0x00000020 + -0x708),
                 *(string *)((int)register0x00000020 + -0x6f8),
                 *(string *)((int)register0x00000020 + -0x6e8),(string *)&DAT_0075cd2c);
      *(undefined8 *)((int)register0x00000020 + -0x490) = extraout_RAX_02;
      *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d14f9;
      flag___FlagSet__Bool
                (flag_CommandLine,*(string *)((int)register0x00000020 + -0x708),true,
                 *(string *)((int)register0x00000020 + -0x6f8),(bool *)0x5);
      if (os_Args.len != 0) break;
      *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d261a;
      runtime_panicBounds();
      register0x00000020 = (BADSPACEBASE *)((int)register0x00000020 + -0x708);
    }
    *(undefined8 *)((int)register0x00000020 + -8) = 0x6d2625;
    runtime_morestack_noctxt();
    unaff_RBP = puVar13;
  } while( true );
  *(undefined8 *)((int)register0x00000020 + -0x498) = extraout_RAX_03;
  *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d1545;
  flag___FlagSet__Parse
            (flag_CommandLine,*(__string *)((int)register0x00000020 + -0x708),
             *(error *)((int)register0x00000020 + -0x6f0));
  if (((*(undefined8 **)((int)register0x00000020 + -0x478))[1] == 0) ||
     (*(char *)**(undefined8 **)((int)register0x00000020 + -0x478) != '/')) {
    *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d22c5;
    runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,~r0_08);
    extraout_RAX_27[1] = 0x1d;
    *extraout_RAX_27 = &DAT_0076587c;
    *(undefined ***)((int)register0x00000020 + -0x470) = &PTR_DAT_00ad1138;
    *(undefined8 **)((int)register0x00000020 + -0x468) = extraout_RAX_27;
    *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d22f3;
    runtime_deferreturn();
    return;
  }
  if (((*(undefined8 **)((int)register0x00000020 + -0x488))[1] != 0) &&
     (~r0_00 = (char *)**(undefined8 **)((int)register0x00000020 + -0x488), *~r0_00 != '/')) {
    *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d1595;
    runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,~r0_00);
    extraout_RAX_04[1] = 0x1e;
    *extraout_RAX_04 = &DAT_00766274;
    *(undefined ***)((int)register0x00000020 + -0x470) = &PTR_DAT_00ad1138;
    *(undefined8 **)((int)register0x00000020 + -0x468) = extraout_RAX_04;
    *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d15c5;
    runtime_deferreturn();
    return;
  }
  puVar1 = *(undefined8 **)((int)register0x00000020 + -0x490);
  if ((puVar1[1] != 0) && (*(char *)*puVar1 != '/')) {
    *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d160e;
    runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,puVar1);
    extraout_RAX_05[1] = 0x1e;
    *extraout_RAX_05 = &DAT_00766292;
    *(undefined ***)((int)register0x00000020 + -0x470) = &PTR_DAT_00ad1138;
    *(undefined8 **)((int)register0x00000020 + -0x468) = extraout_RAX_05;
    *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d163c;
    runtime_deferreturn();
    return;
  }
  sVar14 = 6;
  puVar1 = (undefined8 *)((int)register0x00000020 + -0x1b8);
  do {
    puVar6 = puVar1;
    *puVar6 = in_XMM15_Qa;
    puVar6[1] = in_XMM15_Qb;
    puVar6[2] = in_XMM15_Qa;
    puVar6[3] = in_XMM15_Qb;
    puVar6[4] = in_XMM15_Qa;
    puVar6[5] = in_XMM15_Qb;
    puVar6[6] = in_XMM15_Qa;
    puVar6[7] = in_XMM15_Qb;
    sVar14 = sVar14 + -1;
    puVar1 = puVar6 + 8;
  } while (sVar14 != 0);
  puVar6[8] = in_XMM15_Qa;
  puVar6[9] = in_XMM15_Qb;
  puVar6[10] = in_XMM15_Qa;
  puVar6[0xb] = in_XMM15_Qb;
  puVar6[0xc] = in_XMM15_Qa;
  puVar6[0xd] = in_XMM15_Qb;
  *(undefined8 *)((int)register0x00000020 + -0x1c8) = in_XMM15_Qa;
  *(undefined8 *)((int)register0x00000020 + -0x1c0) = in_XMM15_Qb;
  *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d16a5;
  main_loadConfig(*(string *)((int)register0x00000020 + -0x708),
                  *(main_GoConfig *)((int)register0x00000020 + -0x6f8),
                  *(error *)((int)register0x00000020 + -0x548));
  sVar14 = 6;
  puVar1 = (undefined8 *)((int)register0x00000020 + -0x1b8);
  puVar6 = (undefined8 *)((int)register0x00000020 + -0x708);
  do {
    puVar9 = puVar6;
    puVar7 = puVar1;
    uVar4 = puVar9[1];
    *puVar7 = *puVar9;
    puVar7[1] = uVar4;
    uVar4 = puVar9[3];
    puVar7[2] = puVar9[2];
    puVar7[3] = uVar4;
    uVar4 = puVar9[5];
    puVar7[4] = puVar9[4];
    puVar7[5] = uVar4;
    uVar4 = puVar9[7];
    puVar7[6] = puVar9[6];
    puVar7[7] = uVar4;
    sVar14 = sVar14 + -1;
    puVar1 = puVar7 + 8;
    puVar6 = puVar9 + 8;
  } while (sVar14 != 0);
  uVar4 = puVar9[9];
  puVar7[8] = puVar9[8];
  puVar7[9] = uVar4;
  uVar4 = puVar9[0xb];
  puVar7[10] = puVar9[10];
  puVar7[0xb] = uVar4;
  uVar4 = puVar9[0xd];
  puVar7[0xc] = puVar9[0xc];
  puVar7[0xd] = uVar4;
  *(undefined8 *)((int)register0x00000020 + -0x1c8) = extraout_RAX_06;
  *(undefined8 *)((int)register0x00000020 + -0x1c0) = extraout_RBX;
  iVar11 = *(int *)((int)register0x00000020 + -0x1c8);
  sVar14 = 6;
  puVar1 = (undefined8 *)((int)register0x00000020 + -0x410);
  puVar6 = (undefined8 *)((int)register0x00000020 + -0x1b8);
  do {
    puVar9 = puVar6;
    puVar7 = puVar1;
    uVar4 = puVar9[1];
    *puVar7 = *puVar9;
    puVar7[1] = uVar4;
    uVar4 = puVar9[3];
    puVar7[2] = puVar9[2];
    puVar7[3] = uVar4;
    uVar4 = puVar9[5];
    puVar7[4] = puVar9[4];
    puVar7[5] = uVar4;
    uVar4 = puVar9[7];
    puVar7[6] = puVar9[6];
    puVar7[7] = uVar4;
    sVar14 = sVar14 + -1;
    puVar1 = puVar7 + 8;
    puVar6 = puVar9 + 8;
  } while (sVar14 != 0);
  uVar4 = puVar9[9];
  puVar7[8] = puVar9[8];
  puVar7[9] = uVar4;
  uVar4 = puVar9[0xb];
  puVar7[10] = puVar9[10];
  puVar7[0xb] = uVar4;
  uVar4 = puVar9[0xd];
  puVar7[0xc] = puVar9[0xc];
  puVar7[0xd] = uVar4;
  if (iVar11 != 0) {
    *(int *)((int)register0x00000020 + -0x470) = iVar11;
    *(undefined8 *)((int)register0x00000020 + -0x468) = extraout_RBX;
    *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d2293;
    runtime_deferreturn();
    return;
  }
  if (**(char **)((int)register0x00000020 + -0x498) != '\0') {
    *(undefined8 *)((int)register0x00000020 + -0x1c8) = in_XMM15_Qa;
    *(undefined8 *)((int)register0x00000020 + -0x1c0) = in_XMM15_Qb;
    sVar14 = 6;
    puVar1 = (undefined8 *)((int)register0x00000020 + -0x708);
    puVar6 = (undefined8 *)((int)register0x00000020 + -0x410);
    do {
      puVar9 = puVar6;
      puVar7 = puVar1;
      uVar4 = puVar9[1];
      *puVar7 = *puVar9;
      puVar7[1] = uVar4;
      uVar4 = puVar9[3];
      puVar7[2] = puVar9[2];
      puVar7[3] = uVar4;
      uVar4 = puVar9[5];
      puVar7[4] = puVar9[4];
      puVar7[5] = uVar4;
      uVar4 = puVar9[7];
      puVar7[6] = puVar9[6];
      puVar7[7] = uVar4;
      sVar14 = sVar14 + -1;
      puVar1 = puVar7 + 8;
      puVar6 = puVar9 + 8;
    } while (sVar14 != 0);
    uVar4 = puVar9[9];
    puVar7[8] = puVar9[8];
    puVar7[9] = uVar4;
    uVar4 = puVar9[0xb];
    puVar7[10] = puVar9[10];
    puVar7[0xb] = uVar4;
    uVar4 = puVar9[0xd];
    puVar7[0xc] = puVar9[0xc];
    puVar7[0xd] = uVar4;
    *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d223c;
    main_newNativeServer
              (*(main_GoConfig *)((int)register0x00000020 + -0x708),
               *(main_packetRouter *)((int)register0x00000020 + -0x558),(main_NativeServer *)0x0,
               *(error *)((int)register0x00000020 + -0x548));
    *(undefined8 *)((int)register0x00000020 + -0x1c8) = extraout_RBX_12;
    *(undefined8 *)((int)register0x00000020 + -0x1c0) = extraout_RCX_05;
    *(undefined8 *)((int)register0x00000020 + -0x470) = extraout_RBX_12;
    *(undefined8 *)((int)register0x00000020 + -0x468) = extraout_RCX_05;
    *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d2265;
    runtime_deferreturn();
    return;
  }
  if (**(int **)((int)register0x00000020 + -0x480) < 3) {
    *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d2185;
    runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,(void *)0x0);
    extraout_RAX_26[1] = 0x2e;
    *extraout_RAX_26 = &DAT_0076ebb4;
    *(undefined ***)((int)register0x00000020 + -0x470) = &PTR_DAT_00ad1138;
    *(undefined8 **)((int)register0x00000020 + -0x468) = extraout_RAX_26;
    *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d21b3;
    runtime_deferreturn();
    return;
  }
  *(undefined8 *)((int)register0x00000020 + -0x1c8) = in_XMM15_Qa;
  *(undefined8 *)((int)register0x00000020 + -0x1c0) = in_XMM15_Qb;
  ~r0_01 = (func__ **)**(undefined8 **)((int)register0x00000020 + -0x490);
  *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d17c9;
  main_startCPUProfile
            (*(string *)((int)register0x00000020 + -0x708),~r0_01,
             *(error *)((int)register0x00000020 + -0x6f8));
  *(int *)((int)register0x00000020 + -0x1c8) = extraout_RBX_00;
  *(undefined8 *)((int)register0x00000020 + -0x1c0) = extraout_RCX;
  if (extraout_RBX_00 != 0) {
    *(int *)((int)register0x00000020 + -0x470) = extraout_RBX_00;
    *(undefined8 *)((int)register0x00000020 + -0x468) = extraout_RCX;
    *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d2153;
    runtime_deferreturn();
    return;
  }
  *(undefined8 *)((int)register0x00000020 + -0x4b8) = extraout_RAX_07;
  *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d17fe;
  runtime_deferprocStack((runtime__defer *)((int)register0x00000020 + -0x4d0));
  uVar8 = **(uintptr **)((int)register0x00000020 + -0x480);
  *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d181e;
  os_newFileFromNewFile
            (uVar8,*(string *)((int)register0x00000020 + -0x708),
             *(os_File **)((int)register0x00000020 + -800));
  if (extraout_RAX_08 == 0) {
    *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d20d8;
    runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,~r0_09);
    extraout_RAX_25[1] = 0x1c;
    *extraout_RAX_25 = &DAT_00764e50;
    *(undefined ***)((int)register0x00000020 + -0x470) = &PTR_DAT_00ad1138;
    *(undefined8 **)((int)register0x00000020 + -0x468) = extraout_RAX_25;
    *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d2106;
    runtime_deferreturn();
    return;
  }
  *(int *)((int)register0x00000020 + -0x4a0) = extraout_RAX_08;
  *(undefined8 *)((int)register0x00000020 + -0x1c8) = in_XMM15_Qa;
  *(undefined8 *)((int)register0x00000020 + -0x1c0) = in_XMM15_Qb;
  *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d1877;
  main_NewPolicy(*(__string *)((int)register0x00000020 + -0x708),
                 *(__string *)((int)register0x00000020 + -0x6f0),
                 *(int *)((int)register0x00000020 + -0x2a8),
                 *(main_Policy **)((int)register0x00000020 + -0x2a0),
                 *(error *)((int)register0x00000020 + -0x6d8));
  *(int *)((int)register0x00000020 + -0x1c8) = extraout_RBX_01;
  *(undefined8 *)((int)register0x00000020 + -0x1c0) = extraout_RCX_00;
  if (extraout_RBX_01 != 0) {
    *(undefined8 *)((int)register0x00000020 + -0x260) = extraout_RCX_00;
    *(int *)((int)register0x00000020 + -0x508) = extraout_RBX_01;
    poVar2 = (os_file *)**(undefined8 **)((int)register0x00000020 + -0x4a0);
    *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d2074;
    os___file__close(poVar2,*(error *)((int)register0x00000020 + -0x708));
    *(undefined8 *)((int)register0x00000020 + -0x1c8) = extraout_RAX_24;
    *(undefined8 *)((int)register0x00000020 + -0x1c0) = extraout_RBX_11;
    *(undefined8 *)((int)register0x00000020 + -0x470) =
         *(undefined8 *)((int)register0x00000020 + -0x508);
    *(undefined8 *)((int)register0x00000020 + -0x468) =
         *(undefined8 *)((int)register0x00000020 + -0x260);
    *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d20a9;
    runtime_deferreturn();
    return;
  }
  *(undefined8 *)((int)register0x00000020 + -0x430) = extraout_RAX_09;
  *(undefined8 *)((int)register0x00000020 + -0x1c8) = in_XMM15_Qa;
  *(undefined8 *)((int)register0x00000020 + -0x1c0) = in_XMM15_Qb;
  *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d18de;
  main_NewPolicy(*(__string *)((int)register0x00000020 + -0x708),
                 *(__string *)((int)register0x00000020 + -0x6f0),
                 *(int *)((int)register0x00000020 + -0x2d8),
                 *(main_Policy **)((int)register0x00000020 + -0x2d0),
                 *(error *)((int)register0x00000020 + -0x6d8));
  *(int *)((int)register0x00000020 + -0x1c8) = extraout_RBX_02;
  *(undefined8 *)((int)register0x00000020 + -0x1c0) = extraout_RCX_01;
  if (extraout_RBX_02 != 0) {
    *(undefined8 *)((int)register0x00000020 + -0x260) = extraout_RCX_01;
    *(int *)((int)register0x00000020 + -0x508) = extraout_RBX_02;
    poVar2 = (os_file *)**(undefined8 **)((int)register0x00000020 + -0x4a0);
    *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d2005;
    os___file__close(poVar2,*(error *)((int)register0x00000020 + -0x708));
    *(undefined8 *)((int)register0x00000020 + -0x1c8) = extraout_RAX_23;
    *(undefined8 *)((int)register0x00000020 + -0x1c0) = extraout_RBX_10;
    *(undefined8 *)((int)register0x00000020 + -0x470) =
         *(undefined8 *)((int)register0x00000020 + -0x508);
    *(undefined8 *)((int)register0x00000020 + -0x468) =
         *(undefined8 *)((int)register0x00000020 + -0x260);
    *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d203a;
    runtime_deferreturn();
    return;
  }
  if (*(int *)((int)register0x00000020 + -0x350) < 1) {
                    /* Unresolved local var: main.Router * legacy@[???] */
    *(undefined1 *)((int)register0x00000020 + -0x541) = 0;
    *(undefined1 *)((int)register0x00000020 + -0x541) =
         *(undefined1 *)((int)register0x00000020 + -0x328);
    *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d1a65;
    main_NewRouter(*(os_File **)((int)register0x00000020 + -0x4a0),
                   *(main_Policy **)((int)register0x00000020 + -0x430),outbound,
                   *(float64 *)((int)register0x00000020 + -0x2e0),
                   *(int *)((int)register0x00000020 + -0x2f0),
                   *(int *)((int)register0x00000020 + -0x2e8),
                   *(__bool *)((int)register0x00000020 + -0x708),
                   (main_Router *)((int)register0x00000020 + -0x541));
    *(main_Router **)((int)register0x00000020 + -0x438) = r;
    iVar11 = *(int *)((int)register0x00000020 + -0x348);
    if (iVar11 == 0) {
      iVar11 = 1;
    }
    *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d1a86;
    main___Router__ConfigureBulkCarriers(r,iVar11,*(error *)((int)register0x00000020 + -0x708));
    if (extraout_RAX_12 != 0) {
      *(undefined8 *)((int)register0x00000020 + -0x420) = extraout_RBX_05;
      *(int *)((int)register0x00000020 + -0x518) = extraout_RAX_12;
      *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d1fa5;
      main___Router__Close
                (*(main_Router **)((int)register0x00000020 + -0x438),
                 *(error *)((int)register0x00000020 + -0x708));
      *(undefined8 *)((int)register0x00000020 + -0x470) =
           *(undefined8 *)((int)register0x00000020 + -0x518);
      *(undefined8 *)((int)register0x00000020 + -0x468) =
           *(undefined8 *)((int)register0x00000020 + -0x420);
      *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d1fca;
      runtime_deferreturn();
      return;
    }
    *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d1aac;
    main___Router__ConfigurePriorityQueue
              (*(main_Router **)((int)register0x00000020 + -0x438),
               *(int *)((int)register0x00000020 + -0x338),*(int *)((int)register0x00000020 + -0x330)
               ,*(error *)((int)register0x00000020 + -0x708));
    if (extraout_RAX_13 != 0) {
      *(undefined8 *)((int)register0x00000020 + -0x420) = extraout_RBX_06;
      *(int *)((int)register0x00000020 + -0x518) = extraout_RAX_13;
      *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d1f45;
      main___Router__Close
                (*(main_Router **)((int)register0x00000020 + -0x438),
                 *(error *)((int)register0x00000020 + -0x708));
      *(undefined8 *)((int)register0x00000020 + -0x470) =
           *(undefined8 *)((int)register0x00000020 + -0x518);
      *(undefined8 *)((int)register0x00000020 + -0x468) =
           *(undefined8 *)((int)register0x00000020 + -0x420);
      *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d1f6a;
      runtime_deferreturn();
      return;
    }
    *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d1aca;
    main___Router__ConfigureTunReadBatch
              (*(main_Router **)((int)register0x00000020 + -0x438),
               *(bool *)((int)register0x00000020 + -0x340),
               *(error *)((int)register0x00000020 + -0x708));
    if (extraout_RAX_14 != 0) {
      *(undefined8 *)((int)register0x00000020 + -0x420) = extraout_RBX_07;
      *(int *)((int)register0x00000020 + -0x518) = extraout_RAX_14;
      *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d1ee5;
      main___Router__Close
                (*(main_Router **)((int)register0x00000020 + -0x438),
                 *(error *)((int)register0x00000020 + -0x708));
      *(undefined8 *)((int)register0x00000020 + -0x470) =
           *(undefined8 *)((int)register0x00000020 + -0x518);
      *(undefined8 *)((int)register0x00000020 + -0x468) =
           *(undefined8 *)((int)register0x00000020 + -0x420);
      *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d1f0a;
      runtime_deferreturn();
      return;
    }
    ~r0_02 = &PTR_DAT_00ad4230;
    uVar4 = *(undefined8 *)((int)register0x00000020 + -0x438);
  }
  else {
    *(undefined8 *)((int)register0x00000020 + -0x1c8) = in_XMM15_Qa;
    *(undefined8 *)((int)register0x00000020 + -0x1c0) = in_XMM15_Qb;
    sVar14 = 3;
    puVar1 = (undefined8 *)((int)register0x00000020 + -0x708);
    puVar6 = (undefined8 *)((int)register0x00000020 + -0x350);
    do {
      puVar9 = puVar6;
      puVar7 = puVar1;
      uVar4 = puVar9[1];
      *puVar7 = *puVar9;
      puVar7[1] = uVar4;
      uVar4 = puVar9[3];
      puVar7[2] = puVar9[2];
      puVar7[3] = uVar4;
      uVar4 = puVar9[5];
      puVar7[4] = puVar9[4];
      puVar7[5] = uVar4;
      uVar4 = puVar9[7];
      puVar7[6] = puVar9[6];
      puVar7[7] = uVar4;
      sVar14 = sVar14 + -1;
      puVar1 = puVar7 + 8;
      puVar6 = puVar9 + 8;
    } while (sVar14 != 0);
    uVar4 = puVar9[9];
    puVar7[8] = puVar9[8];
    puVar7[9] = uVar4;
    uVar4 = puVar9[10];
    puVar7[9] = puVar9[9];
    puVar7[10] = uVar4;
    *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d197b;
    main_NewPoolRouter(*(os_File **)((int)register0x00000020 + -0x4a0),
                       *(main_Policy **)((int)register0x00000020 + -0x430),outbound,
                       *(main_TunConfig *)((int)register0x00000020 + -0x708),(main_PoolRouter *)0x0,
                       *(error *)((int)register0x00000020 + -0x630));
    *(int *)((int)register0x00000020 + -0x1c8) = extraout_RBX_03;
    *(undefined8 *)((int)register0x00000020 + -0x1c0) = extraout_RCX_02;
    if (extraout_RBX_03 != 0) {
      *(undefined8 *)((int)register0x00000020 + -0x260) = extraout_RCX_02;
      *(int *)((int)register0x00000020 + -0x508) = extraout_RBX_03;
      poVar2 = (os_file *)**(undefined8 **)((int)register0x00000020 + -0x4a0);
      *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d19bd;
      os___file__close(poVar2,*(error *)((int)register0x00000020 + -0x708));
      *(undefined8 *)((int)register0x00000020 + -0x1c8) = extraout_RAX_11;
      *(undefined8 *)((int)register0x00000020 + -0x1c0) = extraout_RBX_04;
      *(undefined8 *)((int)register0x00000020 + -0x470) =
           *(undefined8 *)((int)register0x00000020 + -0x508);
      *(undefined8 *)((int)register0x00000020 + -0x468) =
           *(undefined8 *)((int)register0x00000020 + -0x260);
      *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d19f2;
      runtime_deferreturn();
      return;
    }
    ~r0_02 = &PTR_DAT_00ad41e8;
    uVar4 = extraout_RAX_10;
  }
  *(undefined8 *)((int)register0x00000020 + -0x448) = uVar4;
  *(undefined ***)((int)register0x00000020 + -0x530) = ~r0_02;
  *(undefined8 *)((int)register0x00000020 + -0x1c8) = in_XMM15_Qa;
  *(undefined8 *)((int)register0x00000020 + -0x1c0) = in_XMM15_Qb;
  sVar14 = 6;
  puVar1 = (undefined8 *)((int)register0x00000020 + -0x708);
  puVar6 = (undefined8 *)((int)register0x00000020 + -0x410);
  do {
    puVar9 = puVar6;
    puVar7 = puVar1;
    uVar4 = puVar9[1];
    *puVar7 = *puVar9;
    puVar7[1] = uVar4;
    uVar4 = puVar9[3];
    puVar7[2] = puVar9[2];
    puVar7[3] = uVar4;
    uVar4 = puVar9[5];
    puVar7[4] = puVar9[4];
    puVar7[5] = uVar4;
    uVar4 = puVar9[7];
    puVar7[6] = puVar9[6];
    puVar7[7] = uVar4;
    sVar14 = sVar14 + -1;
    puVar1 = puVar7 + 8;
    puVar6 = puVar9 + 8;
  } while (sVar14 != 0);
  uVar4 = puVar9[9];
  puVar7[8] = puVar9[8];
  puVar7[9] = uVar4;
  uVar4 = puVar9[0xb];
  puVar7[10] = puVar9[10];
  puVar7[0xb] = uVar4;
  uVar4 = puVar9[0xd];
  puVar7[0xc] = puVar9[0xc];
  puVar7[0xd] = uVar4;
  *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d1b65;
  main_newNativeServer
            (*(main_GoConfig *)((int)register0x00000020 + -0x708),
             *(main_packetRouter *)((int)register0x00000020 + -0x558),(main_NativeServer *)~r0_02,
             *(error *)((int)register0x00000020 + -0x548));
  *(int *)((int)register0x00000020 + -0x1c8) = extraout_RBX_08;
  *(undefined8 *)((int)register0x00000020 + -0x1c0) = extraout_RCX_03;
  if (extraout_RBX_08 != 0) {
    *(int *)((int)register0x00000020 + -0x508) = extraout_RBX_08;
    *(undefined8 *)((int)register0x00000020 + -0x260) = extraout_RCX_03;
    pcVar3 = *(code **)(*(int *)((int)register0x00000020 + -0x530) + 0x20);
    *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d1e88;
    (*pcVar3)(*(undefined8 *)((int)register0x00000020 + -0x448));
    *(undefined8 *)((int)register0x00000020 + -0x470) =
         *(undefined8 *)((int)register0x00000020 + -0x508);
    *(undefined8 *)((int)register0x00000020 + -0x468) =
         *(undefined8 *)((int)register0x00000020 + -0x260);
    *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d1ead;
    runtime_deferreturn();
    return;
  }
  *(undefined8 *)((int)register0x00000020 + -0x458) = extraout_RAX_15;
  *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d1ba5;
  main_Endpoint_String
            (*(main_Endpoint *)((int)register0x00000020 + -0x708),
             *(string *)((int)register0x00000020 + -0x6f0));
  *(undefined8 *)((int)register0x00000020 + -0x1c8) = in_XMM15_Qa;
  *(undefined8 *)((int)register0x00000020 + -0x1c0) = in_XMM15_Qb;
  *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d1bc5;
  net_Listen(*(string *)((int)register0x00000020 + -0x708),
             *(string *)((int)register0x00000020 + -0x6f8),
             *(net_Listener *)((int)register0x00000020 + -0x6e8),
             *(error *)((int)register0x00000020 + -0x6d8));
  *(int *)((int)register0x00000020 + -0x1c8) = extraout_RCX_04;
  *(void **)((int)register0x00000020 + -0x1c0) = ~r0_10;
  if (extraout_RCX_04 != 0) {
    *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d1e05;
    main___NativeServer__Close
              (*(main_NativeServer **)((int)register0x00000020 + -0x458),
               *(error *)((int)register0x00000020 + -0x708));
    *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d1e1b;
    runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,~r0_12);
    extraout_RAX_22[1] = 0xf;
    *extraout_RAX_22 =
         "listener failedcollector_errorwritten_packetsflow_lane_dropsflow_queue_peak: cannot parse ,M3.2.0,M11.1.0missing addressunknown networkPartial ContentRequest TimeoutLength RequiredNot ImplementedGateway Timeoutunexpected typebad trailer keyAccept-Encodingnegative offsetnot a directorycopy_file_range/proc/self/mapsno such processadvertise errornetwork is downno medium foundkey has expiredbad system callcomputeMaxProcsupdateMaxProcsGallocmRInternalGC (fractional)write heap dumpasyncpreemptoffcheckfinalizerstracebacklabelsforce gc (idle)sync.Mutex.Lockruntime.Goschedmalloc deadlockruntime error: scan missed a gmisaligned maskruntime: min = runtime: inUse=runtime: max = requested skip=bad panic stackrecovery failedmorestack on g0stopm holding pstartm: m has ppreempt SPWRITEmissing mcache?ms: gomaxprocs=randinit missed]\n\tmorebuf={pc:: no frame (sp=runtime: frame ts set in timertraceback stuckunexpected kindrecord overflowbad certificatePKCS1WithSHA256PKCS1WithSHA384PKCS1WithSHA512ClientAuthType(extensions typeextensions dataunknown versionclient finishedserver finishedinvalid argSize<invalid Value>476837158203125invalid bitSizeinvalid pointerurlstrictcolonsAccept-LanguageX-Forwarded-For/etc/mime.typesapplication/pdfapplication/zipapplication/oggfont/collectionPRIORITY_UPDATEHalfClosedLocalnegative updatex-forwarded-forhttp2xconnect=1trailers_pseudobad_path_methodnot in a cgroupincomplete linejstmpllitinterptarinsecurepathx509usepolicieszipinsecurepathx509keypairleafinvalid integerkeyEnciphermentunsupported KEM0601021504Z0700escape sequenceJan _2 15:04:05accept-encodingaccept-languageinvalid booleannon-minimal tagunknown Go typeavx512vpopcntdqflow_queue_dropsflow_queue_bytesinvalid endpointinvalid listenercannot open page/proc/self/statm.native-status-*invalid v4 HELLOinvalid v5 HELLObinary.BigEndiantime: bad [0-9]*0123456789abcdefinvalid duration/etc/resolv.confhostLookupOrder=non-IPv4 addressnon-IPv6 addressunknown network no colon on linehttpcookiemaxnumContent-EncodingUnencryptedHTTP2Already ReportedMultiple Choice..." /* TRUNCATED STRING LITERAL */
    ;
    *(undefined ***)((int)register0x00000020 + -0x470) = &PTR_DAT_00ad1138;
    *(undefined8 **)((int)register0x00000020 + -0x468) = extraout_RAX_22;
    *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d1e49;
    runtime_deferreturn();
    return;
  }
  *(undefined8 *)((int)register0x00000020 + -0x440) = extraout_RBX_09;
  *(undefined8 *)((int)register0x00000020 + -0x528) = extraout_RAX_16;
  *(undefined8 *)((int)register0x00000020 + -0x260) =
       **(undefined8 **)((int)register0x00000020 + -0x488);
  *(undefined8 *)((int)register0x00000020 + -0x510) =
       (*(undefined8 **)((int)register0x00000020 + -0x488))[1];
  *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d1c25;
  runtime_mallocgcSmallScanNoHeaderSC4(0x20,(internal_abi_Type *)&DAT_00aa7df8,true,~r0_10);
  extraout_RAX_17->fn = (uintptr)main_run_gowrap1;
  if (runtime_writeBarrier._0_4_ == 0) {
    uVar8 = *(uintptr *)((int)register0x00000020 + -0x458);
    uVar10 = *(uintptr *)((int)register0x00000020 + -0x260);
    prVar5 = extraout_RAX_17;
  }
  else {
    *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d1c4f;
    runtime_gcWriteBarrier2();
    uVar8 = *(uintptr *)((int)register0x00000020 + -0x458);
    *extraout_R11 = uVar8;
    uVar10 = *(uintptr *)((int)register0x00000020 + -0x260);
    extraout_R11[1] = uVar10;
    prVar5 = extraout_RAX_18;
  }
  prVar5[1].fn = uVar8;
  prVar5[3].fn = *(uintptr *)((int)register0x00000020 + -0x510);
  prVar5[2].fn = uVar10;
  *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d1c7f;
  runtime_newproc(prVar5);
  *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d1c90;
  runtime_makechan((internal_abi_ChanType *)&DAT_00a63dc8,1,~r0_03);
  *(undefined8 *)((int)register0x00000020 + -0x450) = extraout_RAX_19;
  *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d1cae;
  runtime_mallocgcSmallScanNoHeaderSC5(0x28,(internal_abi_Type *)&DAT_00ab08f0,true,~r0_11);
  extraout_RAX_20->fn = (uintptr)main_run_func1;
  if (runtime_writeBarrier._0_4_ == 0) {
    uVar8 = *(uintptr *)((int)register0x00000020 + -0x450);
    uVar10 = *(uintptr *)((int)register0x00000020 + -0x458);
    uVar12 = *(uintptr *)((int)register0x00000020 + -0x440);
    prVar5 = extraout_RAX_20;
  }
  else {
    *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d1ce5;
    runtime_gcWriteBarrier3();
    uVar8 = *(uintptr *)((int)register0x00000020 + -0x450);
    *extraout_R11_00 = uVar8;
    uVar10 = *(uintptr *)((int)register0x00000020 + -0x458);
    extraout_R11_00[1] = uVar10;
    uVar12 = *(uintptr *)((int)register0x00000020 + -0x440);
    extraout_R11_00[2] = uVar12;
    prVar5 = extraout_RAX_21;
  }
  prVar5[1].fn = uVar8;
  prVar5[2].fn = uVar10;
  prVar5[3].fn = *(uintptr *)((int)register0x00000020 + -0x528);
  prVar5[4].fn = uVar12;
  *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d1d25;
  runtime_newproc(prVar5);
  *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d1d36;
  runtime_makechan((internal_abi_ChanType *)&DAT_00a64008,4,~r0_04);
  *(chan<__os_Signal *)((int)register0x00000020 + -0x460) = c;
  *(undefined8 *)((int)register0x00000020 + -0x1f8) = in_XMM15_Qa;
  *(undefined8 *)((int)register0x00000020 + -0x1f0) = in_XMM15_Qb;
  *(undefined8 *)((int)register0x00000020 + -0x1e8) = in_XMM15_Qa;
  *(undefined8 *)((int)register0x00000020 + -0x1e0) = in_XMM15_Qb;
  *(undefined8 *)((int)register0x00000020 + -0x1d8) = in_XMM15_Qa;
  *(undefined8 *)((int)register0x00000020 + -0x1d0) = in_XMM15_Qb;
  *(internal_abi_ITab **)((int)register0x00000020 + -0x1f8) = os_Interrupt.tab;
  *(void **)((int)register0x00000020 + -0x1f0) = os_Interrupt.data;
  *(undefined ***)((int)register0x00000020 + -0x1e8) = &PTR_DAT_00ad25f8;
  *(undefined **)((int)register0x00000020 + -0x1e0) = &DAT_0077e600;
  *(undefined ***)((int)register0x00000020 + -0x1d8) = &PTR_DAT_00ad25f8;
  *(undefined **)((int)register0x00000020 + -0x1d0) = &runtime_gcbits__;
  *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d1db3;
  os_signal_Notify(c,*(__os_Signal *)((int)register0x00000020 + -0x708));
  *(code **)((int)register0x00000020 + -0x218) = main_run_deferwrap2;
  *(undefined8 *)((int)register0x00000020 + -0x210) =
       *(undefined8 *)((int)register0x00000020 + -0x460);
  *(undefined1 **)((int)register0x00000020 + -0x4e8) =
       (undefined1 *)((int)register0x00000020 + -0x218);
  *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d1def;
  runtime_deferprocStack((runtime__defer *)((int)register0x00000020 + -0x500));
  iVar11 = extraout_R9;
  uVar4 = extraout_R10;
  while( true ) {
    *(undefined8 *)((int)register0x00000020 + -0x208) = in_XMM15_Qa;
    *(undefined8 *)((int)register0x00000020 + -0x200) = in_XMM15_Qb;
                    /* Unresolved local var: error err@[???] */
    *(undefined8 *)((int)register0x00000020 + -0x1c8) = in_XMM15_Qa;
    *(undefined8 *)((int)register0x00000020 + -0x1c0) = in_XMM15_Qb;
    *(undefined8 *)((int)register0x00000020 + -0x228) =
         *(undefined8 *)((int)register0x00000020 + -0x460);
    *(undefined1 **)((int)register0x00000020 + -0x220) =
         (undefined1 *)((int)register0x00000020 + -0x208);
    *(undefined8 *)((int)register0x00000020 + -0x238) =
         *(undefined8 *)((int)register0x00000020 + -0x450);
    *(undefined1 **)((int)register0x00000020 + -0x230) =
         (undefined1 *)((int)register0x00000020 + -0x1c8);
    *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d2394;
    runtime_selectgo((runtime_scase *)((int)register0x00000020 + -0x238),
                     (uint16 *)((int)register0x00000020 + -0x538),(uintptr *)0x0,0,2,true,iVar11,
                     SUB81(uVar4,0));
    if (extraout_RAX_28 == 0) {
      *(undefined8 *)((int)register0x00000020 + -0x520) =
           *(undefined8 *)((int)register0x00000020 + -0x1c8);
      *(undefined8 *)((int)register0x00000020 + -0x428) =
           *(undefined8 *)((int)register0x00000020 + -0x1c0);
      *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d2565;
      main___NativeServer__Close
                (*(main_NativeServer **)((int)register0x00000020 + -0x458),
                 *(error *)((int)register0x00000020 + -0x708));
      if (*(int *)((int)register0x00000020 + -0x520) != 0) {
        *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d258d;
        errors_Is(*(error *)((int)register0x00000020 + -0x708),
                  *(error *)((int)register0x00000020 + -0x6f8),
                  SUB81(*(int *)((int)register0x00000020 + -0x520),0));
        if (extraout_AL_00 == '\0') {
          *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d25ce;
          runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,~r0_15);
          extraout_RAX_35[1] = 0x1b;
          *extraout_RAX_35 = &DAT_00764523;
          *(undefined ***)((int)register0x00000020 + -0x470) = &PTR_DAT_00ad1138;
          *(undefined8 **)((int)register0x00000020 + -0x468) = extraout_RAX_35;
          *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d25fc;
          runtime_deferreturn();
          return;
        }
      }
      *(undefined8 *)((int)register0x00000020 + -0x470) = in_XMM15_Qa;
      *(undefined8 *)((int)register0x00000020 + -0x468) = in_XMM15_Qb;
      *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d259f;
      runtime_deferreturn();
      return;
    }
    ~r0_05 = extraout_RCX_06;
    if (*(undefined ***)((int)register0x00000020 + -0x208) != &PTR_DAT_00ad25f8) break;
    *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d23c5;
    runtime_ifaceeq((internal_abi_ITab *)&PTR_DAT_00ad25f8,&runtime_gcbits__,
                    *(void **)((int)register0x00000020 + -0x200),~r0_07);
    ~r0_05 = extraout_RCX_07;
    if (extraout_AL == '\0') break;
                    /* Unresolved local var: chan_struct_{} closed@[???]
                       Unresolved local var: os.Signal sig@[???] */
    *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d231e;
    main___NativeServer__loadCertificate
              (*(main_NativeServer **)((int)register0x00000020 + -0x458),true,
               *(error *)((int)register0x00000020 + -0x708));
    iVar11 = extraout_R9_00;
    uVar4 = extraout_R10_00;
  }
  *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d23db;
  runtime_makechan((internal_abi_ChanType *)&DAT_00a64088,0,~r0_05);
  *(undefined8 *)((int)register0x00000020 + -0x418) = extraout_RAX_29;
  *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d23f9;
  runtime_mallocgcSmallScanNoHeaderSC3(0x18,(internal_abi_Type *)&DAT_00aa7cc8,true,~r0_13);
  extraout_RAX_30->fn = (uintptr)main_run_func2;
  if (runtime_writeBarrier._0_4_ == 0) {
    uVar8 = *(uintptr *)((int)register0x00000020 + -0x458);
    uVar10 = *(uintptr *)((int)register0x00000020 + -0x418);
    prVar5 = extraout_RAX_30;
  }
  else {
    *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d2425;
    runtime_gcWriteBarrier2();
    uVar8 = *(uintptr *)((int)register0x00000020 + -0x458);
    *extraout_R11_01 = uVar8;
    uVar10 = *(uintptr *)((int)register0x00000020 + -0x418);
    extraout_R11_01[1] = uVar10;
    prVar5 = extraout_RAX_31;
  }
  prVar5[1].fn = uVar8;
  prVar5[2].fn = uVar10;
  *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d2449;
  runtime_newproc(prVar5);
  *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d2458;
  time_NewTimer(5000000000,~r0_06);
  uVar4 = *extraout_RAX_32;
  *(undefined8 *)((int)register0x00000020 + -600) = in_XMM15_Qa;
  *(undefined8 *)((int)register0x00000020 + -0x250) = in_XMM15_Qb;
  *(undefined8 *)((int)register0x00000020 + -0x248) = in_XMM15_Qa;
  *(undefined8 *)((int)register0x00000020 + -0x240) = in_XMM15_Qb;
  *(undefined8 *)((int)register0x00000020 + -0x248) =
       *(undefined8 *)((int)register0x00000020 + -0x418);
  *(undefined8 *)((int)register0x00000020 + -600) = uVar4;
  *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d24a8;
  runtime_selectgo((runtime_scase *)((int)register0x00000020 + -600),
                   (uint16 *)((int)register0x00000020 + -0x540),(uintptr *)0x0,0,2,true,~r0_16,~r1);
  if (extraout_RAX_33 == 0) {
    *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d24c5;
    runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,~r0_14);
    extraout_RAX_34[1] = 0x1a;
    *extraout_RAX_34 = &DAT_00763d1d;
    *(undefined ***)((int)register0x00000020 + -0x470) = &PTR_DAT_00ad1138;
    *(undefined8 **)((int)register0x00000020 + -0x468) = extraout_RAX_34;
    *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d24f3;
    runtime_deferreturn();
    return;
  }
  *(undefined8 *)((int)register0x00000020 + -0x470) = in_XMM15_Qa;
  *(undefined8 *)((int)register0x00000020 + -0x468) = in_XMM15_Qb;
  *(undefined8 *)((int)register0x00000020 + -0x710) = 0x6d251a;
  runtime_deferreturn();
  return;
}

