// rea decompile_all
// name: main.newNativeServer
// address: 0x6e0880
// body: available
// range: 0x6e0880-0x6e0e84 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


void main_newNativeServer(main_GoConfig c,main_packetRouter r,main_NativeServer *~r0,error ~r1)

{
  uint8 *puVar1;
  func_net_Conn__error *pfVar2;
  func_net_Conn__error *dst;
  func_net_Conn__error *pfVar3;
  internal_abi_ITab *extraout_RAX;
  main_NativeServer *extraout_RAX_00;
  void *dst_00;
  main_NativeServer *pmVar4;
  func_net_Conn__error **extraout_RAX_01;
  func_net_Conn__error **extraout_RAX_02;
  func_net_Conn__error **ppfVar5;
  int extraout_RAX_03;
  log_Logger *extraout_RAX_04;
  net_http_Server *extraout_RAX_05;
  net_http_Server *extraout_RAX_06;
  net_http_Server *pnVar6;
  crypto_tls_Config *extraout_RAX_07;
  string *extraout_RAX_08;
  string *extraout_RAX_09;
  string *psVar7;
  func__crypto_tls_ClientHelloInfo____crypto_tls_Certificate__error_ **extraout_RAX_10;
  func__crypto_tls_ClientHelloInfo____crypto_tls_Certificate__error_ **extraout_RAX_11;
  func__crypto_tls_ClientHelloInfo____crypto_tls_Certificate__error_ **ppfVar8;
  net_http_HTTP2Config *extraout_RAX_12;
  net_http_HTTP2Config *extraout_RAX_13;
  net_http_HTTP2Config *pnVar9;
  func_net_Listener__context_Context **extraout_RAX_14;
  func_net_Listener__context_Context **extraout_RAX_15;
  func_net_Listener__context_Context **ppfVar10;
  main_GoConfig *pmVar11;
  main_GoConfig *pmVar12;
  context_CancelFunc **~r0_00;
  main_NativeServer *extraout_RCX;
  main_NativeServer *pmVar13;
  crypto_tls_Config *extraout_RCX_00;
  crypto_tls_Config *pcVar14;
  net_http_Server *extraout_RCX_01;
  net_http_Server *pnVar15;
  void *in_RBX;
  func_net_Listener__context_Context *~r0_01;
  void *~r0_02;
  void *extraout_RBX;
  void *extraout_RBX_00;
  void *pvVar16;
  crypto_tls_Config *extraout_RBX_01;
  sdword sVar17;
  undefined8 extraout_RSI;
  int extraout_RSI_00;
  int extraout_RSI_01;
  undefined8 extraout_RSI_02;
  net_http_Server *extraout_RSI_03;
  undefined8 extraout_RDI;
  void *~r0_03;
  void *extraout_RDI_00;
  void *extraout_RDI_01;
  void *extraout_RDI_02;
  void *extraout_RDI_03;
  net_http_Server *extraout_RDI_04;
  int iVar18;
  undefined8 extraout_RDI_05;
  undefined8 extraout_R8;
  undefined8 extraout_R8_00;
  undefined8 extraout_R9;
  undefined8 *extraout_R11;
  undefined8 *extraout_R11_00;
  int *extraout_R11_01;
  int *extraout_R11_02;
  int *extraout_R11_03;
  int *extraout_R11_04;
  undefined8 *extraout_R11_05;
  undefined8 *extraout_R11_06;
  int unaff_R14;
  bool bVar19;
  undefined1 uStack0000000000000000;
  io_Writer in_stack_ffffffffffffff80;
  string in_stack_ffffffffffffff90;
  uintptr err_itab;
  uintptr ctx_itab;
  uint8 *err_data;
  uint8 *ctx_data;
  
                    /* Unresolved local var: main.GoConfig * &c@[???]
                       Unresolved local var: context.CancelFunc * * cancel@[???]
                       Unresolved local var: main.NativeServer * n@[???]
                       Unresolved local var: context.Context ctx@[???] */
  while (&uStack0000000000000000 <= *(undefined1 **)(unaff_R14 + 0x10)) {
    runtime_morestack_noctxt();
  }
  runtime_newobject((internal_abi_Type *)&DAT_00ac71e0,in_RBX);
  if (runtime_writeBarrier._0_4_ != 0) {
    runtime_wbMove((internal_abi_Type *)&DAT_00ac71e0,dst,&c);
  }
  sVar17 = 6;
  pfVar2 = dst;
  pmVar12 = &c;
  do {
    pmVar11 = pmVar12;
    pfVar3 = pfVar2;
    iVar18 = (pmVar11->Role).len;
    *(uint8 **)pfVar3 = (pmVar11->Role).str;
    *(int *)(pfVar3 + 8) = iVar18;
    iVar18 = (pmVar11->Mode).len;
    *(uint8 **)(pfVar3 + 0x10) = (pmVar11->Mode).str;
    *(int *)(pfVar3 + 0x18) = iVar18;
    iVar18 = (pmVar11->Token).len;
    *(uint8 **)(pfVar3 + 0x20) = (pmVar11->Token).str;
    *(int *)(pfVar3 + 0x28) = iVar18;
    iVar18 = (pmVar11->Listen).Host.len;
    *(uint8 **)(pfVar3 + 0x30) = (pmVar11->Listen).Host.str;
    *(int *)(pfVar3 + 0x38) = iVar18;
    pmVar12 = (main_GoConfig *)&(pmVar11->Listen).Port;
    sVar17 = sVar17 + -1;
    pfVar2 = pfVar3 + 0x40;
  } while (sVar17 != 0);
  puVar1 = (pmVar11->Target).Host.str;
  *(int *)(pfVar3 + 0x40) = *(int *)pmVar12;
  *(uint8 **)(pfVar3 + 0x48) = puVar1;
  iVar18 = (pmVar11->Target).Port;
  *(int *)(pfVar3 + 0x50) = (pmVar11->Target).Host.len;
  *(int *)(pfVar3 + 0x58) = iVar18;
  puVar1 = (pmVar11->Cert).str;
  *(int *)(pfVar3 + 0x60) = pmVar11->PoolPort;
  *(uint8 **)(pfVar3 + 0x68) = puVar1;
  context_WithCancel(in_stack_ffffffffffffff80,(context_Context)in_stack_ffffffffffffff90,
                     (context_CancelFunc **)&PTR_DAT_00ad39e0);
  runtime_newobject((internal_abi_Type *)&DAT_00ac7390,~r0_01);
  if (runtime_writeBarrier._0_4_ != 0) {
    pvVar16 = (extraout_RAX_00->router).data;
    runtime_gcWriteBarrier8();
    *extraout_R11 = in_RBX;
    extraout_R11[1] = pvVar16;
    extraout_R11[2] = ~r0_01;
    extraout_R11[3] = extraout_RSI;
    extraout_R11[4] = ~r0_00;
    extraout_R11[5] = extraout_RDI;
    extraout_R11[6] = extraout_R8;
    extraout_R11[7] = extraout_R9;
    runtime_wbMove((internal_abi_Type *)&DAT_00ac71e0,dst_00,dst);
  }
  sVar17 = 6;
  pmVar13 = extraout_RAX_00;
  pfVar2 = dst;
  do {
    pfVar3 = pfVar2;
    pmVar4 = pmVar13;
    iVar18 = *(int *)(pfVar3 + 8);
    (pmVar4->cfg).Role.str = *(uint8 **)pfVar3;
    (pmVar4->cfg).Role.len = iVar18;
    iVar18 = *(int *)(pfVar3 + 0x18);
    (pmVar4->cfg).Mode.str = *(uint8 **)(pfVar3 + 0x10);
    (pmVar4->cfg).Mode.len = iVar18;
    iVar18 = *(int *)(pfVar3 + 0x28);
    (pmVar4->cfg).Token.str = *(uint8 **)(pfVar3 + 0x20);
    (pmVar4->cfg).Token.len = iVar18;
    iVar18 = *(int *)(pfVar3 + 0x38);
    (pmVar4->cfg).Listen.Host.str = *(uint8 **)(pfVar3 + 0x30);
    (pmVar4->cfg).Listen.Host.len = iVar18;
    pmVar13 = (main_NativeServer *)&(pmVar4->cfg).Listen.Port;
    sVar17 = sVar17 + -1;
    pfVar2 = pfVar3 + 0x40;
  } while (sVar17 != 0);
  puVar1 = *(uint8 **)(pfVar3 + 0x48);
  *(int *)pmVar13 = *(int *)(pfVar3 + 0x40);
  (pmVar4->cfg).Target.Host.str = puVar1;
  iVar18 = *(int *)(pfVar3 + 0x58);
  (pmVar4->cfg).Target.Host.len = *(int *)(pfVar3 + 0x50);
  (pmVar4->cfg).Target.Port = iVar18;
  puVar1 = *(uint8 **)(pfVar3 + 0x68);
  (pmVar4->cfg).PoolPort = *(int *)(pfVar3 + 0x60);
  (pmVar4->cfg).Cert.str = puVar1;
  (extraout_RAX_00->router).tab = (internal_abi_ITab *)~r0;
  (extraout_RAX_00->router).data = in_RBX;
  (extraout_RAX_00->ctx).tab = extraout_RAX;
  (extraout_RAX_00->ctx).data = ~r0_01;
  extraout_RAX_00->cancel = ~r0_00;
  extraout_RAX_00->configureSocket =
       (func_net_Conn__error **)&PTR_main_configureAcceptedTCP_00ad4e48;
  extraout_RAX_00->configurePriority =
       (func_net_Conn__string__error **)&PTR_main_configureTCPCongestion_00ad4e50;
  pmVar13 = extraout_RAX_00;
  if (*(int *)(dst + 0xa8) != 0) {
    runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a99c18,true,~r0_00);
    *extraout_RAX_01 = main_newNativeServer_func1;
    if (runtime_writeBarrier._0_4_ == 0) {
      ppfVar5 = extraout_RAX_01;
    }
    else {
      ppfVar5 = extraout_RAX_00->configureSocket;
      runtime_gcWriteBarrier3();
      *extraout_R11_00 = dst;
      extraout_R11_00[1] = extraout_RAX_02;
      extraout_R11_00[2] = ppfVar5;
      ppfVar5 = extraout_RAX_02;
      pmVar13 = extraout_RCX;
    }
    ppfVar5[1] = dst;
    pmVar13->configureSocket = ppfVar5;
  }
                    /* Unresolved local var: error err@[???] */
  main___NativeServer__loadCertificate(pmVar13,false,in_stack_ffffffffffffff80);
  if (extraout_RAX_03 != 0) {
    (**~r0_00)();
    return;
  }
  log_New(in_stack_ffffffffffffff80,in_stack_ffffffffffffff90,(int)io_Discard.tab,io_Discard.data);
  runtime_newobject((internal_abi_Type *)&DAT_00acc370,~r0_02);
  (extraout_RAX_05->Handler).tab = (internal_abi_ITab *)&PTR_DAT_00ad10b8;
  pnVar6 = extraout_RAX_05;
  pvVar16 = extraout_RBX;
  if (runtime_writeBarrier._0_4_ != 0) {
    runtime_gcWriteBarrier1();
    *extraout_R11_01 = (int)extraout_RAX_00;
    pnVar6 = extraout_RAX_06;
    pvVar16 = extraout_RBX_00;
  }
  (pnVar6->Handler).data = extraout_RAX_00;
  pnVar6->ReadHeaderTimeout = 10000000000;
  pnVar6->ReadTimeout = 10000000000;
  pnVar6->IdleTimeout = 120000000000;
  pnVar6->MaxHeaderBytes = 0x1ec0;
  runtime_newobject((internal_abi_Type *)&DAT_00acca40,pvVar16);
  extraout_RAX_07->MinVersion = 0x304;
  extraout_RAX_07->MaxVersion = 0x304;
  runtime_mallocgcSmallScanNoHeaderSC4(0x20,(internal_abi_Type *)&DAT_00a5ea58,true,~r0_03);
  extraout_RAX_08->len = 2;
  extraout_RAX_08->str = &DAT_0075b00e;
  extraout_RAX_08[1].len = 8;
  extraout_RAX_08[1].str = &DAT_0075bd8b;
  (extraout_RAX_07->NextProtos).len = 2;
  (extraout_RAX_07->NextProtos).cap = 2;
  psVar7 = extraout_RAX_08;
  pcVar14 = extraout_RAX_07;
  pvVar16 = extraout_RDI_00;
  if (runtime_writeBarrier._0_4_ != 0) {
    psVar7 = (extraout_RAX_07->NextProtos).array;
    runtime_gcWriteBarrier2();
    *extraout_R11_02 = (int)extraout_RAX_09;
    extraout_R11_02[1] = (int)psVar7;
    psVar7 = extraout_RAX_09;
    pcVar14 = extraout_RCX_00;
    pvVar16 = extraout_RDI_01;
  }
  (pcVar14->NextProtos).array = psVar7;
  runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a99c98,true,pvVar16);
  *extraout_RAX_10 = main_newNativeServer_func2;
  if (runtime_writeBarrier._0_4_ == 0) {
    ppfVar8 = extraout_RAX_10;
    pnVar15 = pnVar6;
    pcVar14 = extraout_RAX_07;
  }
  else {
    pcVar14 = pnVar6->TLSConfig;
    runtime_gcWriteBarrier5();
    *extraout_R11_03 = (int)extraout_RAX_00;
    extraout_R11_03[1] = (int)extraout_RAX_11;
    extraout_R11_03[2] = extraout_RSI_00;
    extraout_R11_03[3] = (int)extraout_RBX_01;
    extraout_R11_03[4] = (int)pcVar14;
    ppfVar8 = extraout_RAX_11;
    pnVar15 = extraout_RCX_01;
    pcVar14 = extraout_RBX_01;
  }
  ppfVar8[1] = (func__crypto_tls_ClientHelloInfo____crypto_tls_Certificate__error_ *)extraout_RAX_00
  ;
  pcVar14->GetCertificate = ppfVar8;
  pnVar15->TLSConfig = pcVar14;
  runtime_newobject((internal_abi_Type *)&DAT_00ac5f40,pcVar14);
  extraout_RAX_12->MaxConcurrentStreams = 0x20;
  extraout_RAX_12->MaxReadFrameSize = 0x4000;
  extraout_RAX_12->MaxReceiveBufferPerStream = 0x400000;
  extraout_RAX_12->MaxReceiveBufferPerConnection = 0x1000000;
  extraout_RAX_12->WriteByteTimeout = 30000000000;
  pnVar9 = extraout_RAX_12;
  pvVar16 = extraout_RDI_02;
  if (runtime_writeBarrier._0_4_ != 0) {
    runtime_gcWriteBarrier4();
    *extraout_R11_04 = (int)extraout_RAX_13;
    extraout_R11_04[1] = extraout_RSI_01;
    extraout_R11_04[2] = (int)extraout_RAX_04;
    extraout_R11_04[3] = (int)extraout_RDI_03;
    pnVar9 = extraout_RAX_13;
    pvVar16 = extraout_RDI_03;
  }
  pnVar6->HTTP2 = pnVar9;
  pnVar6->ErrorLog = extraout_RAX_04;
  runtime_mallocgcSmallScanNoHeaderSC3(0x18,(internal_abi_Type *)&DAT_00a99e98,true,pvVar16);
  *extraout_RAX_14 = main_newNativeServer_func3;
  extraout_RAX_14[1] = (func_net_Listener__context_Context *)extraout_RAX;
  if (runtime_writeBarrier._0_4_ == 0) {
    ppfVar10 = extraout_RAX_14;
  }
  else {
    runtime_gcWriteBarrier5();
    *extraout_R11_05 = ~r0_01;
    extraout_R11_05[1] = extraout_RAX_15;
    extraout_R11_05[2] = extraout_R8_00;
    extraout_R11_05[3] = extraout_RDI_04;
    extraout_R11_05[4] = extraout_RSI_02;
    ppfVar10 = extraout_RAX_15;
    pnVar6 = extraout_RDI_04;
  }
  ppfVar10[2] = ~r0_01;
  pnVar6->BaseContext = ppfVar10;
  extraout_RAX_00->http = pnVar6;
  if (*(int *)(dst + 0xb8) == 0) {
    iVar18 = *(int *)(dst + 200);
    if (iVar18 == 0) {
      iVar18 = 1;
    }
    bVar19 = iVar18 == 2;
  }
  else {
    bVar19 = true;
  }
  if ((bVar19) || (0 < *(int *)(dst + 0xc0))) {
    pnVar6 = extraout_RAX_00->http;
    if (runtime_writeBarrier._0_4_ != 0) {
      runtime_gcWriteBarrier1();
      *extraout_R11_06 = extraout_RDI_05;
      pnVar6 = extraout_RSI_03;
    }
    pnVar6->ConnContext =
         (func_context_Context__net_Conn__context_Context **)
         &PTR_main_priorityConnectionContext_00ad4e58;
  }
  return;
}

