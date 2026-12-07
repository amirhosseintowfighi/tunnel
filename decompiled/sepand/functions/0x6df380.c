// rea decompile_all
// name: main.(*GoConfig).validate
// address: 0x6df380
// body: available
// range: 0x6df380-0x6e0572 inclusive
// range: 0x6e0591-0x6e0878 inclusive
// non_contiguous: true
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* WARNING: Variable defined which should be unmapped: addr_1 */

void main___GoConfig__validate(main_GoConfig *c,error ~r0)

{
  double dVar1;
  uint uVar2;
  string s;
  string s_00;
  string s_01;
  string a0;
  string a0_00;
  string a0_01;
  string a0_02;
  string name;
  io_Reader r;
  __string sources;
  __string sources_00;
  uint8 ~r0_00 [16];
  uint8 ~r0_01 [16];
  string a1;
  string a1_00;
  string a1_01;
  string a1_02;
  error ~r1;
  __uint8 ~r0_02;
  __string destinations;
  __string destinations_00;
  string ~r0_03;
  string ~r0_04;
  string ~r0_05;
  string ~r0_06;
  error ~r1_00;
  error ~r1_01;
  error ~r1_02;
  char extraout_AL;
  char extraout_AL_00;
  char extraout_AL_01;
  dword extraout_EAX;
  undefined8 *extraout_RAX;
  undefined8 *extraout_RAX_00;
  undefined8 *extraout_RAX_01;
  undefined8 *extraout_RAX_02;
  undefined8 *extraout_RAX_03;
  undefined8 *extraout_RAX_04;
  undefined8 *extraout_RAX_05;
  undefined8 *extraout_RAX_06;
  undefined8 *extraout_RAX_07;
  undefined8 *extraout_RAX_08;
  main_GoConfig *extraout_RAX_09;
  undefined8 *extraout_RAX_10;
  undefined8 *extraout_RAX_11;
  undefined8 *extraout_RAX_12;
  undefined8 *extraout_RAX_13;
  undefined8 *extraout_RAX_14;
  undefined8 *extraout_RAX_15;
  uint8 *puVar3;
  string *extraout_RAX_16;
  uint8 *extraout_RAX_17;
  uint8 *extraout_RAX_18;
  string *extraout_RAX_19;
  uint8 *extraout_RAX_20;
  uint8 *extraout_RAX_21;
  string *extraout_RAX_22;
  uint8 *extraout_RAX_23;
  uint8 *extraout_RAX_24;
  string *extraout_RAX_25;
  uint8 *extraout_RAX_26;
  uint8 *extraout_RAX_27;
  main_GoConfig *pmVar4;
  uint8 *extraout_RAX_28;
  uint8 *extraout_RAX_29;
  undefined8 extraout_RAX_30;
  undefined8 *extraout_RAX_31;
  undefined8 *extraout_RAX_32;
  undefined8 *puVar5;
  uint8 *extraout_RAX_33;
  uint8 *extraout_RAX_34;
  undefined8 *extraout_RAX_35;
  undefined8 *extraout_RAX_36;
  undefined8 *extraout_RAX_37;
  undefined8 *extraout_RAX_38;
  undefined8 *extraout_RAX_39;
  undefined8 *extraout_RAX_40;
  undefined8 *extraout_RAX_41;
  undefined **ppuVar6;
  int iVar7;
  undefined8 extraout_RCX;
  undefined8 extraout_RCX_00;
  undefined8 extraout_RCX_01;
  undefined8 extraout_RCX_02;
  main_GoConfig *extraout_RCX_03;
  int extraout_RCX_04;
  uint8 *puVar8;
  uint8 **ppuVar9;
  uint extraout_RBX;
  int extraout_RBX_00;
  int extraout_RBX_01;
  int extraout_RBX_02;
  int extraout_RBX_03;
  int extraout_RBX_04;
  int extraout_RBX_05;
  int extraout_RBX_06;
  int extraout_RBX_07;
  int extraout_RBX_08;
  undefined8 extraout_RSI;
  void *in_RDI;
  void *extraout_RDI;
  void *extraout_RDI_00;
  void *extraout_RDI_01;
  void *extraout_RDI_02;
  void *extraout_RDI_03;
  void *extraout_RDI_04;
  void *~r0_07;
  void *extraout_RDI_05;
  void *extraout_RDI_06;
  void *extraout_RDI_07;
  void *extraout_RDI_08;
  void *extraout_RDI_09;
  void *extraout_RDI_10;
  void *~r0_08;
  void *~r0_09;
  void *extraout_RDI_11;
  void *extraout_RDI_12;
  void *pvVar10;
  void *extraout_RDI_13;
  uint pos;
  main_GoConfig *extraout_R10;
  main_GoConfig *extraout_R10_00;
  main_GoConfig *extraout_R10_01;
  main_GoConfig *extraout_R10_02;
  dword dVar11;
  int iVar12;
  undefined8 *extraout_R11;
  undefined8 *extraout_R11_00;
  undefined8 *extraout_R11_01;
  undefined8 *extraout_R11_02;
  undefined8 *extraout_R11_03;
  undefined8 *extraout_R11_04;
  undefined8 *extraout_R11_05;
  undefined8 *extraout_R11_06;
  int unaff_R14;
  bool bVar13;
  internal_abi_ITab *in_XMM15_Qa;
  void *in_XMM15_Qb;
  internal_abi_ITab *in_stack_fffffffffffffee0;
  void *in_stack_fffffffffffffee8;
  internal_abi_ITab *in_stack_fffffffffffffef0;
  void *in_stack_fffffffffffffef8;
  uint8 *in_stack_ffffffffffffff00;
  internal_abi_ITab *in_stack_ffffffffffffff08;
  internal_abi_ITab *in_stack_ffffffffffffff10;
  uint8 addr_1 [16];
  uint8 addr [16];
  int s_len;
  int ip_len;
  runtime__defer local_a0;
  undefined8 local_70;
  error ~r0_local;
  uint8 *s_ptr;
  uint8 *ip_ptr;
  func__ *local_38 [2];
  uint8 *local_28;
  int iStack_20;
  uint8 *local_18;
  int iStack_10;
  
  while (&local_a0 <= *(runtime__defer **)(unaff_R14 + 0x10)) {
    runtime_morestack_noctxt();
    in_RDI = extraout_RDI_13;
  }
  ~r0_local.tab = in_XMM15_Qa;
  ~r0_local.data = in_XMM15_Qb;
  uVar2 = (c->Tun).Connections;
  if (0x20 < uVar2) {
    runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,in_RDI);
    extraout_RAX_07[1] = 0x19;
    *extraout_RAX_07 = &DAT_00763452;
    ~r0_local.tab = (internal_abi_ITab *)&PTR_DAT_00ad1138;
    runtime_deferreturn();
    return;
  }
  if ((0 < (int)uVar2) && ((c->PriorityTCPCongestion).len != 0)) {
    runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,in_RDI);
    extraout_RAX[1] = 0x23;
    *extraout_RAX = &DAT_00769413;
    ~r0_local.tab = (internal_abi_ITab *)&PTR_DAT_00ad1138;
    runtime_deferreturn();
    return;
  }
  if ((c->Tun).BulkCarriers == 0) {
    (c->Tun).BulkCarriers = 1;
  }
  iVar7 = (c->Tun).BulkCarriers;
  if ((iVar7 != 1) && (iVar7 != 2)) {
    runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,in_RDI);
    extraout_RAX_00[1] = 0x1c;
    *extraout_RAX_00 = &DAT_00764ec0;
    ~r0_local.tab = (internal_abi_ITab *)&PTR_DAT_00ad1138;
    runtime_deferreturn();
    return;
  }
  if ((c->Tun).PriorityQueueBytes == 0) {
    (c->Tun).PriorityQueueBytes = 0x10000;
  }
  if ((c->Tun).PriorityQueueAgeMS == 0) {
    (c->Tun).PriorityQueueAgeMS = 100;
  }
                    /* Unresolved local var: error err@[???] */
  if ((c->Tun).PriorityQueueBytes - 0x10000U < 0xf0001) {
    if ((c->Tun).PriorityQueueAgeMS - 100U < 0x385) {
      ppuVar6 = (undefined **)0x0;
      puVar5 = (undefined8 *)0x0;
    }
    else {
      runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,in_RDI);
      extraout_RAX_01[1] = 0x32;
      *extraout_RAX_01 = &DAT_00770659;
      ppuVar6 = &PTR_DAT_00ad1138;
      puVar5 = extraout_RAX_01;
      in_RDI = extraout_RDI;
    }
  }
  else {
    runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,in_RDI);
    extraout_RAX_02[1] = 0x36;
    *extraout_RAX_02 = &DAT_00771804;
    ppuVar6 = &PTR_DAT_00ad1138;
    puVar5 = extraout_RAX_02;
    in_RDI = extraout_RDI_00;
  }
  if ((internal_abi_ITab *)ppuVar6 != (internal_abi_ITab *)0x0) {
    ~r0_local.tab = (internal_abi_ITab *)ppuVar6;
    ~r0_local.data = puVar5;
    runtime_deferreturn();
    return;
  }
  iVar7 = (c->TCPCongestion).len;
  if (((iVar7 != 0) &&
      (((puVar8 = (c->TCPCongestion).str, iVar7 != 5 || (*(sdword *)puVar8 != 0x69627563)) ||
       (puVar8[4] != 99)))) &&
     (((iVar7 != 3 || (*(short *)puVar8 != 0x6262)) || (puVar8[2] != 0x72)))) {
    runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,in_RDI);
    extraout_RAX_06[1] = 0x1d;
    *extraout_RAX_06 = &DAT_007658d3;
    ~r0_local.tab = (internal_abi_ITab *)&PTR_DAT_00ad1138;
    runtime_deferreturn();
    return;
  }
  iVar7 = (c->PriorityTCPCongestion).len;
  if (((iVar7 != 0) &&
      (((puVar8 = (c->PriorityTCPCongestion).str, iVar7 != 5 || (*(sdword *)puVar8 != 0x69627563))
       || (puVar8[4] != 99)))) &&
     (((iVar7 != 3 || (*(short *)puVar8 != 0x6262)) || (puVar8[2] != 0x72)))) {
    runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,in_RDI);
    extraout_RAX_05[1] = 0x26;
    *extraout_RAX_05 = &DAT_0076b058;
    ~r0_local.tab = (internal_abi_ITab *)&PTR_DAT_00ad1138;
    runtime_deferreturn();
    return;
  }
  if ((((c->Role).len != 4) || (*(sdword *)(c->Role).str != 0x6e617269)) ||
     (((c->Mode).len != 3 ||
      ((puVar8 = (c->Mode).str, *(short *)puVar8 != 0x7574 || (puVar8[2] != 0x6e)))))) {
    runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,in_RDI);
    extraout_RAX_04[1] = 0x1f;
    *extraout_RAX_04 = &DAT_00766b5c;
    ~r0_local.tab = (internal_abi_ITab *)&PTR_DAT_00ad1138;
    runtime_deferreturn();
    return;
  }
  iVar7 = (c->Token).len;
  if (0xfe0 < iVar7 - 0x20U) {
    runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,in_RDI);
    extraout_RAX_03[1] = 0x14;
    *extraout_RAX_03 =
         "invalid access tokenstatus exceeds boundtime: invalid number/usr/share/zoneinfo/flag: help requestedinvalid DNS responseunexpected network: httplaxcontentlengthinvalid header valueRequest URI Too LongUnprocessable EntityInsufficient Storagemalformed ELF binaryinvalid request codebad font file formatconnection timed outis a named type filekey has been revokedstopped (tty output)urgent I/O conditionmissing IPv6 addressunexpected characternegative Prefix bitsinvalid write resultfloating point errorGC sweep terminationResetDebugLog (test)chan send (nil chan)flushing proc cachesSIGALRM: alarm clockSIGTERM: termination__vdso_clock_gettimeclose of nil channelinconsistent lockedmnotetsleep not on g0bad system page size to unallocated span/gc/scan/stack:bytes/gc/scan/total:bytes/gc/heap/frees:bytes/gc/gomemlimit:bytesp mcache not flushed markroot jobs done\npacer: assist ratio=workbuf is not emptybad use of bucket.mpbad use of bucket.bpruntime: totalAlloc=runtime: double waitpreempt off reason: \" set to old value \"forcegc: phase errorgopark: bad g statusgo of nil func valueselectgo: bad wakeupsemaRoot rotateRightreflect.makeFuncStubtrace: out of memorywirep: already in gounknown PSK identitycertificate requiredcipher_suites kdf_idjson: Unmarshal(nil)json: Unmarshal(nil json: error calling reflect.Value.IsZeroreflect.Value.SetInt37252902984619140625header line too longpad length too largehttp2: stream closedMAX_HEADER_LIST_SIZEconnection error: %sframe_settings_mod_6No space found in %qconn_close_lost_pingsettings_big_or_dupsinvalid use of queueflate: closed writerx509usefallbackrootsgetCert can\'t be nilinvalid UTF-8 stringx509: malformed spkiunsupported KDF %04xinvalid integer typeUnmarshalJSON methodUnmarshalText methodnumber has no digitsbad karatsuba lengthasn1: syntax error: sha3: Sum after Readnative_tun_read_batchpriority_queue_age_msinvalid carrier countinvalid carrier tuplereflect.Value.Complextime zone offset hourunsupported operationflag %q begins with -%s flag redefined: %ssingle-request-reopenparsenetlinkroutea..." /* TRUNCATED STRING LITERAL */
    ;
    ~r0_local.tab = (internal_abi_ITab *)&PTR_DAT_00ad1138;
    runtime_deferreturn();
    return;
  }
                    /* Unresolved local var: uint8 b@[???] */
  for (iVar12 = 0; iVar12 < iVar7; iVar12 = iVar12 + 1) {
    if (0x5d < (byte)((c->Token).str[iVar12] - 0x21)) {
      runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,in_RDI);
      extraout_RAX_08[1] = 0x14;
      *extraout_RAX_08 =
           "invalid access tokenstatus exceeds boundtime: invalid number/usr/share/zoneinfo/flag: help requestedinvalid DNS responseunexpected network: httplaxcontentlengthinvalid header valueRequest URI Too LongUnprocessable EntityInsufficient Storagemalformed ELF binaryinvalid request codebad font file formatconnection timed outis a named type filekey has been revokedstopped (tty output)urgent I/O conditionmissing IPv6 addressunexpected characternegative Prefix bitsinvalid write resultfloating point errorGC sweep terminationResetDebugLog (test)chan send (nil chan)flushing proc cachesSIGALRM: alarm clockSIGTERM: termination__vdso_clock_gettimeclose of nil channelinconsistent lockedmnotetsleep not on g0bad system page size to unallocated span/gc/scan/stack:bytes/gc/scan/total:bytes/gc/heap/frees:bytes/gc/gomemlimit:bytesp mcache not flushed markroot jobs done\npacer: assist ratio=workbuf is not emptybad use of bucket.mpbad use of bucket.bpruntime: totalAlloc=runtime: double waitpreempt off reason: \" set to old value \"forcegc: phase errorgopark: bad g statusgo of nil func valueselectgo: bad wakeupsemaRoot rotateRightreflect.makeFuncStubtrace: out of memorywirep: already in gounknown PSK identitycertificate requiredcipher_suites kdf_idjson: Unmarshal(nil)json: Unmarshal(nil json: error calling reflect.Value.IsZeroreflect.Value.SetInt37252902984619140625header line too longpad length too largehttp2: stream closedMAX_HEADER_LIST_SIZEconnection error: %sframe_settings_mod_6No space found in %qconn_close_lost_pingsettings_big_or_dupsinvalid use of queueflate: closed writerx509usefallbackrootsgetCert can\'t be nilinvalid UTF-8 stringx509: malformed spkiunsupported KDF %04xinvalid integer typeUnmarshalJSON methodUnmarshalText methodnumber has no digitsbad karatsuba lengthasn1: syntax error: sha3: Sum after Readnative_tun_read_batchpriority_queue_age_msinvalid carrier countinvalid carrier tuplereflect.Value.Complextime zone offset hourunsupported operationflag %q begins with -%s flag redefined: %ssingle-request-reopenparsenetlinkroutea..." /* TRUNCATED STRING LITERAL */
      ;
      ~r0_local.tab = (internal_abi_ITab *)&PTR_DAT_00ad1138;
      runtime_deferreturn();
      return;
    }
  }
  if (((c->Listen).Host.len == 0) || (0xfffe < (c->Listen).Port - 1U)) {
    runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,in_RDI);
    extraout_RAX_14[1] = 0x10;
    *extraout_RAX_14 =
         "invalid listenercannot open page/proc/self/statm.native-status-*invalid v4 HELLOinvalid v5 HELLObinary.BigEndiantime: bad [0-9]*0123456789abcdefinvalid duration/etc/resolv.confhostLookupOrder=non-IPv4 addressnon-IPv6 addressunknown network no colon on linehttpcookiemaxnumContent-EncodingUnencryptedHTTP2Already ReportedMultiple ChoicesPayment RequiredUpgrade Requiredinvalid argumentinvalid exchangeobject is remotemessage too longno route to hostremote I/O errorstopped (signal)context canceledinteger overflowdecoratemappingsgcshrinkstackofftracefpunwindoffGC scavenge waitGC worker (idle)page trace flushselect (durable)SIGNONE: no trap__vdso_getrandomheap reservation/gc/gogc:percent, not a functiongc: unswept span KiB work (bg),  mheap.sweepgen=runtime: nelems=workbuf is emptymSpanList.removemSpanList.insertbad special kindpage alloc indexbad summary dataruntime: addr = runtime: base = runtime: head =  already; errno=\nruntime stack:\ninvalid g statusGOTRACEBACK=nonebad g transitionschedule: in cgoreflect mismatch untyped locals missing stackmapbad symbol tablenon-Go function\npointerless type not in ranges:\ngetrandom statessigaction failedno renegotiationSignatureScheme(len out of rangeGo struct field : value of type GODEBUG: value \"2384185791015625invalid bit size0123456789ABCDEFinvalid dns nameRCodeFormatErrorunpacking headerinvalid host: %wProxy-ConnectionWww-AuthenticateContent-Languageapplication/wasmHalfClosedRemoteSETTINGS_TIMEOUTFRAME_SIZE_ERRORinvalid settingssetting_win_sizestream_went_downover_max_streamscontent-encodingallowmultiplevcscryptocustomranddataEnciphermentinvalid key sizeTLSv1.3-SHA2-256TLSv1.2-SHA2-256content-languagecontent-locationwww-authenticateinvalid encodingdivision by zerolength too largeavx512vpclmulqdqpriority_overflownative_send_lanesflow_queue_limitsbulk_target_bytesreflect.Value.IntTime.AppendText: corrupt zip file fractional second0123456789ABCDEFX0123456789abcdefxTransfer-EncodingIf-Modified-Sincemessage too largeunencrypted_http2Moved PermanentlyFailed DependencyToo Many Request..." /* TRUNCATED STRING LITERAL */
    ;
    ~r0_local.tab = (internal_abi_ITab *)&PTR_DAT_00ad1138;
    runtime_deferreturn();
    return;
  }
  pmVar4 = c;
  if ((c->Target).Host.len == 0) {
    iVar7 = c->PoolPort;
    (c->Target).Host.len = 9;
    (c->Target).Port = iVar7;
    if (runtime_writeBarrier._0_4_ != 0) {
      puVar8 = (c->Target).Host.str;
      runtime_gcWriteBarrier1();
      *extraout_R11 = puVar8;
      pmVar4 = extraout_RAX_09;
      in_RDI = extraout_RDI_01;
    }
    (pmVar4->Target).Host.str = (uint8 *)0x75c18e;
  }
  if (((((pmVar4->Target).Host.len != 9) ||
       (puVar8 = (pmVar4->Target).Host.str, *(int *)puVar8 != 0x2e302e302e373231)) ||
      (puVar8[8] != 0x31)) || (0xfffe < (pmVar4->Target).Port - 1U)) {
    runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,in_RDI);
    extraout_RAX_13[1] = 0x27;
    *extraout_RAX_13 = &DAT_0076b9fe;
    ~r0_local.tab = (internal_abi_ITab *)&PTR_DAT_00ad1138;
    runtime_deferreturn();
    return;
  }
  if ((pmVar4->Cert).len == 0) {
    bVar13 = false;
  }
  else {
    bVar13 = *(pmVar4->Cert).str == 0x2f;
  }
  if (bVar13) {
    if ((pmVar4->Key).len == 0) {
      bVar13 = false;
    }
    else {
      bVar13 = *(pmVar4->Key).str == 0x2f;
    }
    if (bVar13) {
      dVar1 = (double)pmVar4->RateMbps;
      if (((dVar1 <= 0.0) && (((dVar1 != 0.0 || (NAN(dVar1))) || ((pmVar4->Tun).Connections < 1))))
         || ((10000.0 < dVar1 || (1.79769313486232e+308 < ABS(dVar1))))) {
        runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,in_RDI);
        extraout_RAX_11[1] = 0xc;
        *extraout_RAX_11 = &DAT_0075d2fc;
        ~r0_local.tab = (internal_abi_ITab *)&PTR_DAT_00ad1138;
        runtime_deferreturn();
        return;
      }
      iVar7 = (pmVar4->Tun).Name.len;
      puVar8 = (pmVar4->Tun).Name.str;
      if (iVar7 < 4) {
        bVar13 = false;
      }
      else {
        bVar13 = *(sdword *)puVar8 == 0x646e7073;
      }
      if ((!bVar13) || (0xf < iVar7)) {
        runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,in_RDI);
        extraout_RAX_10[1] = 0x17;
        *extraout_RAX_10 = &DAT_0076237c;
        ~r0_local.tab = (internal_abi_ITab *)&PTR_DAT_00ad1138;
        runtime_deferreturn();
        return;
      }
                    /* Unresolved local var: int32 ch@[???] */
      pos = 0;
      while ((int)pos < iVar7) {
        dVar11 = (dword)puVar8[pos];
        if (puVar8[pos] < 0x80) {
          pos = pos + 1;
        }
        else {
          s.len = (int)in_stack_fffffffffffffee8;
          s.str = (uint8 *)in_stack_fffffffffffffee0;
          runtime_decoderune(s,(uint)puVar8,(int32)iVar7,pos);
                    /* Unresolved local var: string ip@[???] */
          pmVar4 = c;
          in_RDI = extraout_RDI_02;
          pos = extraout_RBX;
          dVar11 = extraout_EAX;
        }
        if ((((0x19 < (dword)(dVar11 - 0x61)) && (0x19 < (dword)(dVar11 - 0x41))) &&
            (9 < (dword)(dVar11 - 0x30))) && ((dVar11 != 0x5f && (dVar11 != 0x2d)))) {
          runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,in_RDI);
          extraout_RAX_15[1] = 0x17;
          *extraout_RAX_15 = &DAT_0076237c;
          ~r0_local.tab = (internal_abi_ITab *)&PTR_DAT_00ad1138;
          runtime_deferreturn();
          return;
        }
      }
      ppuVar9 = &local_28;
      iStack_20 = (pmVar4->Tun).LocalIP.len;
      local_28 = (pmVar4->Tun).LocalIP.str;
      iStack_10 = (pmVar4->Tun).PeerIP.len;
      local_18 = (pmVar4->Tun).PeerIP.str;
      iVar7 = 0;
      do {
        if (1 < iVar7) {
          if ((pmVar4->Tun).PeerIP.len == (pmVar4->Tun).LocalIP.len) {
            runtime_memequal();
            if (extraout_AL_01 != '\0') {
              runtime_mallocgcSmallScanNoHeaderSC2
                        (0x10,(internal_abi_Type *)&DAT_00a95380,true,~r0_07);
              extraout_RAX_40[1] = 0x1c;
              *extraout_RAX_40 = &DAT_00764ef8;
              ~r0_local.tab = (internal_abi_ITab *)&PTR_DAT_00ad1138;
              runtime_deferreturn();
              return;
            }
            pmVar4 = c;
            in_RDI = ~r0_07;
          }
          if ((pmVar4->Tun).MTU == 0) {
            (pmVar4->Tun).MTU = 0x578;
          }
          if (0x20e8 < (pmVar4->Tun).MTU - 0x240U) {
            runtime_mallocgcSmallScanNoHeaderSC2
                      (0x10,(internal_abi_Type *)&DAT_00a95380,true,in_RDI);
            extraout_RAX_39[1] = 0xb;
            *extraout_RAX_39 = &DAT_0075cd63;
            ~r0_local.tab = (internal_abi_ITab *)&PTR_DAT_00ad1138;
            runtime_deferreturn();
            return;
          }
          if ((pmVar4->Tun).BatchBytes == 0) {
            (pmVar4->Tun).BatchBytes = 0x8000;
          }
          if (0xfa86 < (pmVar4->Tun).BatchBytes - 0x57aU) {
            runtime_mallocgcSmallScanNoHeaderSC2
                      (0x10,(internal_abi_Type *)&DAT_00a95380,true,in_RDI);
            extraout_RAX_38[1] = 0x13;
            *extraout_RAX_38 = &DAT_0076029b;
            ~r0_local.tab = (internal_abi_ITab *)&PTR_DAT_00ad1138;
            runtime_deferreturn();
            return;
          }
          dVar1 = (double)(pmVar4->Tun).ShapeMbps;
          if ((dVar1 == 0.0) && (!NAN(dVar1))) {
            (pmVar4->Tun).ShapeMbps = (float64)((double)pmVar4->RateMbps * 0.92);
          }
          dVar1 = (double)(pmVar4->Tun).ShapeMbps;
          if (((0.0 < dVar1) ||
              (((dVar1 == 0.0 && (!NAN(dVar1))) && (0 < (pmVar4->Tun).Connections)))) &&
             ((dVar1 <= 10000.0 && (ABS(dVar1) <= 1.79769313486232e+308)))) {
            if ((pmVar4->Tun).LocalSources.array == (string *)0x0) {
              runtime_mallocgcSmallScanNoHeaderSC2
                        (0x10,(internal_abi_Type *)&DAT_00a5dcd8,true,in_RDI);
              a0.len = (int)in_stack_fffffffffffffee8;
              a0.str = (uint8 *)in_stack_fffffffffffffee0;
              a1.len = (int)in_stack_fffffffffffffef8;
              a1.str = (uint8 *)in_stack_fffffffffffffef0;
              ~r0_03.len = (int)in_stack_ffffffffffffff08;
              ~r0_03.str = in_stack_ffffffffffffff00;
              runtime_concatstring2((runtime_tmpBuf *)0x0,a0,a1,~r0_03);
              extraout_RAX_16->len = extraout_RBX_00;
              if (runtime_writeBarrier._0_4_ == 0) {
                puVar8 = extraout_RAX_17;
                in_RDI = extraout_RDI_05;
                pmVar4 = c;
              }
              else {
                puVar8 = extraout_RAX_16->str;
                runtime_gcWriteBarrier4();
                *extraout_R11_00 = extraout_RAX_18;
                extraout_R11_00[1] = puVar8;
                extraout_R11_00[2] = extraout_RAX_16;
                extraout_R11_00[3] = extraout_RCX;
                puVar8 = extraout_RAX_18;
                in_RDI = extraout_RDI_06;
                pmVar4 = extraout_R10;
              }
              extraout_RAX_16->str = puVar8;
              (pmVar4->Tun).LocalSources.len = 1;
              (pmVar4->Tun).LocalSources.cap = 1;
              (pmVar4->Tun).LocalSources.array = extraout_RAX_16;
            }
            if ((pmVar4->Tun).LocalDestinations.array == (string *)0x0) {
              runtime_mallocgcSmallScanNoHeaderSC2
                        (0x10,(internal_abi_Type *)&DAT_00a5dcd8,true,in_RDI);
              a0_00.len = (int)in_stack_fffffffffffffee8;
              a0_00.str = (uint8 *)in_stack_fffffffffffffee0;
              a1_00.len = (int)in_stack_fffffffffffffef8;
              a1_00.str = (uint8 *)in_stack_fffffffffffffef0;
              ~r0_04.len = (int)in_stack_ffffffffffffff08;
              ~r0_04.str = in_stack_ffffffffffffff00;
              runtime_concatstring2((runtime_tmpBuf *)0x0,a0_00,a1_00,~r0_04);
              extraout_RAX_19->len = extraout_RBX_01;
              if (runtime_writeBarrier._0_4_ == 0) {
                puVar8 = extraout_RAX_20;
                in_RDI = extraout_RDI_07;
                pmVar4 = c;
              }
              else {
                puVar8 = extraout_RAX_19->str;
                runtime_gcWriteBarrier4();
                *extraout_R11_01 = extraout_RAX_21;
                extraout_R11_01[1] = puVar8;
                extraout_R11_01[2] = extraout_RAX_19;
                extraout_R11_01[3] = extraout_RCX_00;
                puVar8 = extraout_RAX_21;
                in_RDI = extraout_RDI_08;
                pmVar4 = extraout_R10_00;
              }
              extraout_RAX_19->str = puVar8;
              (pmVar4->Tun).LocalDestinations.len = 1;
              (pmVar4->Tun).LocalDestinations.cap = 1;
              (pmVar4->Tun).LocalDestinations.array = extraout_RAX_19;
            }
            if ((pmVar4->Tun).PeerSources.array == (string *)0x0) {
              runtime_mallocgcSmallScanNoHeaderSC2
                        (0x10,(internal_abi_Type *)&DAT_00a5dcd8,true,in_RDI);
              a0_01.len = (int)in_stack_fffffffffffffee8;
              a0_01.str = (uint8 *)in_stack_fffffffffffffee0;
              a1_01.len = (int)in_stack_fffffffffffffef8;
              a1_01.str = (uint8 *)in_stack_fffffffffffffef0;
              ~r0_05.len = (int)in_stack_ffffffffffffff08;
              ~r0_05.str = in_stack_ffffffffffffff00;
              runtime_concatstring2((runtime_tmpBuf *)0x0,a0_01,a1_01,~r0_05);
              extraout_RAX_22->len = extraout_RBX_02;
              if (runtime_writeBarrier._0_4_ == 0) {
                puVar8 = extraout_RAX_23;
                in_RDI = extraout_RDI_09;
                pmVar4 = c;
              }
              else {
                puVar8 = extraout_RAX_22->str;
                runtime_gcWriteBarrier4();
                *extraout_R11_02 = extraout_RAX_24;
                extraout_R11_02[1] = puVar8;
                extraout_R11_02[2] = extraout_RAX_22;
                extraout_R11_02[3] = extraout_RCX_01;
                puVar8 = extraout_RAX_24;
                in_RDI = extraout_RDI_10;
                pmVar4 = extraout_R10_01;
              }
              extraout_RAX_22->str = puVar8;
              (pmVar4->Tun).PeerSources.len = 1;
              (pmVar4->Tun).PeerSources.cap = 1;
              (pmVar4->Tun).PeerSources.array = extraout_RAX_22;
            }
            if ((pmVar4->Tun).PeerDestinations.array == (string *)0x0) {
              runtime_mallocgcSmallScanNoHeaderSC2
                        (0x10,(internal_abi_Type *)&DAT_00a5dcd8,true,in_RDI);
              a0_02.len = (int)in_stack_fffffffffffffee8;
              a0_02.str = (uint8 *)in_stack_fffffffffffffee0;
              a1_02.len = (int)in_stack_fffffffffffffef8;
              a1_02.str = (uint8 *)in_stack_fffffffffffffef0;
              ~r0_06.len = (int)in_stack_ffffffffffffff08;
              ~r0_06.str = in_stack_ffffffffffffff00;
              runtime_concatstring2((runtime_tmpBuf *)0x0,a0_02,a1_02,~r0_06);
              extraout_RAX_25->len = extraout_RBX_03;
              if (runtime_writeBarrier._0_4_ == 0) {
                puVar8 = extraout_RAX_26;
                pmVar4 = c;
              }
              else {
                puVar8 = extraout_RAX_25->str;
                runtime_gcWriteBarrier4();
                *extraout_R11_03 = extraout_RAX_27;
                extraout_R11_03[1] = puVar8;
                extraout_R11_03[2] = extraout_RAX_25;
                extraout_R11_03[3] = extraout_RCX_02;
                puVar8 = extraout_RAX_27;
                pmVar4 = extraout_R10_02;
              }
              extraout_RAX_25->str = puVar8;
              (pmVar4->Tun).PeerDestinations.len = 1;
              (pmVar4->Tun).PeerDestinations.cap = 1;
              (pmVar4->Tun).PeerDestinations.array = extraout_RAX_25;
                    /* Unresolved local var: error err@[???] */
            }
            sources.len = (int)in_stack_fffffffffffffee8;
            sources.array = (string *)in_stack_fffffffffffffee0;
            sources.cap = (int)in_stack_fffffffffffffef0;
            destinations.len = (int)in_stack_ffffffffffffff00;
            destinations.array = in_stack_fffffffffffffef8;
            destinations.cap = (int)in_stack_ffffffffffffff08;
            ~r1_01.data = (void *)addr_1._0_8_;
            ~r1_01.tab = in_stack_ffffffffffffff10;
            main_NewPolicy(sources,destinations,(int)(pmVar4->Tun).PeerSources.array,
                           (main_Policy *)(pmVar4->Tun).PeerSources.len,~r1_01);
            if (extraout_RBX_04 != 0) {
              runtime_deferreturn();
              return;
            }
                    /* Unresolved local var: error err@[???] */
            sources_00.len = (int)in_stack_fffffffffffffee8;
            sources_00.array = (string *)in_stack_fffffffffffffee0;
            sources_00.cap = (int)in_stack_fffffffffffffef0;
            destinations_00.len = (int)in_stack_ffffffffffffff00;
            destinations_00.array = in_stack_fffffffffffffef8;
            destinations_00.cap = (int)in_stack_ffffffffffffff08;
            ~r1_02.data = (void *)addr_1._0_8_;
            ~r1_02.tab = in_stack_ffffffffffffff10;
            main_NewPolicy(sources_00,destinations_00,(int)(c->Tun).LocalSources.array,
                           (main_Policy *)(c->Tun).LocalSources.len,~r1_02);
            if (extraout_RBX_05 != 0) {
              runtime_deferreturn();
              return;
            }
            runtime_newobject((internal_abi_Type *)&DAT_00a601b0,(void *)0x0);
            extraout_RAX_28[0] = '<';
            extraout_RAX_28[1] = '!';
            extraout_RAX_28[2] = 'd';
            extraout_RAX_28[3] = 'o';
            extraout_RAX_28[4] = 'c';
            extraout_RAX_28[5] = 't';
            extraout_RAX_28[6] = 'y';
            extraout_RAX_28[7] = 'p';
            extraout_RAX_28[8] = 'e';
            extraout_RAX_28[9] = ' ';
            extraout_RAX_28[10] = 'h';
            extraout_RAX_28[0xb] = 't';
            extraout_RAX_28[0xc] = 'm';
            extraout_RAX_28[0xd] = 'l';
            extraout_RAX_28[0xe] = '>';
            extraout_RAX_28[0xf] = '<';
            extraout_RAX_28[0x10] = 'h';
            extraout_RAX_28[0x11] = 't';
            extraout_RAX_28[0x12] = 'm';
            extraout_RAX_28[0x13] = 'l';
            extraout_RAX_28[0x14] = ' ';
            extraout_RAX_28[0x15] = 'l';
            extraout_RAX_28[0x16] = 'a';
            extraout_RAX_28[0x17] = 'n';
            extraout_RAX_28[0x18] = 'g';
            extraout_RAX_28[0x19] = '=';
            extraout_RAX_28[0x1a] = '\"';
            extraout_RAX_28[0x1b] = 'e';
            extraout_RAX_28[0x1c] = 'n';
            extraout_RAX_28[0x1d] = '\"';
            extraout_RAX_28[0x1e] = '>';
            extraout_RAX_28[0x1f] = '<';
            extraout_RAX_28[0x20] = 't';
            extraout_RAX_28[0x21] = 'i';
            extraout_RAX_28[0x22] = 't';
            extraout_RAX_28[0x23] = 'l';
            extraout_RAX_28[0x24] = 'e';
            extraout_RAX_28[0x25] = '>';
            extraout_RAX_28[0x26] = 'W';
            extraout_RAX_28[0x27] = 'e';
            extraout_RAX_28[0x28] = 'l';
            extraout_RAX_28[0x29] = 'c';
            extraout_RAX_28[0x2a] = 'o';
            extraout_RAX_28[0x2b] = 'm';
            extraout_RAX_28[0x2c] = 'e';
            extraout_RAX_28[0x2d] = '<';
            extraout_RAX_28[0x2e] = '/';
            extraout_RAX_28[0x2f] = 't';
            extraout_RAX_28[0x30] = 'i';
            extraout_RAX_28[0x31] = 't';
            extraout_RAX_28[0x32] = 'l';
            extraout_RAX_28[0x33] = 'e';
            extraout_RAX_28[0x34] = '>';
            extraout_RAX_28[0x35] = '<';
            extraout_RAX_28[0x36] = 'b';
            extraout_RAX_28[0x37] = 'o';
            extraout_RAX_28[0x38] = 'd';
            extraout_RAX_28[0x39] = 'y';
            extraout_RAX_28[0x3a] = '>';
            extraout_RAX_28[0x3b] = '<';
            extraout_RAX_28[0x3c] = 'h';
            extraout_RAX_28[0x3d] = '1';
            extraout_RAX_28[0x3e] = '>';
            extraout_RAX_28[0x3f] = 'W';
            extraout_RAX_28[0x40] = 'e';
            extraout_RAX_28[0x41] = 'l';
            extraout_RAX_28[0x42] = 'c';
            extraout_RAX_28[0x43] = 'o';
            extraout_RAX_28[0x44] = 'm';
            extraout_RAX_28[0x45] = 'e';
            extraout_RAX_28[0x46] = '<';
            extraout_RAX_28[0x47] = '/';
            extraout_RAX_28[0x48] = 'h';
            extraout_RAX_28[0x49] = '1';
            extraout_RAX_28[0x4a] = '>';
            extraout_RAX_28[0x4b] = '<';
            extraout_RAX_28[0x4c] = '/';
            extraout_RAX_28[0x4d] = 'b';
            extraout_RAX_28[0x4e] = 'o';
            extraout_RAX_28[0x4f] = 'd';
            extraout_RAX_28[0x4a] = '>';
            extraout_RAX_28[0x4b] = '<';
            extraout_RAX_28[0x4c] = '/';
            extraout_RAX_28[0x4d] = 'b';
            extraout_RAX_28[0x4e] = 'o';
            extraout_RAX_28[0x4f] = 'd';
            extraout_RAX_28[0x50] = 'y';
            extraout_RAX_28[0x51] = '>';
            extraout_RAX_28[0x52] = '<';
            extraout_RAX_28[0x53] = '/';
            extraout_RAX_28[0x54] = 'h';
            extraout_RAX_28[0x55] = 't';
            extraout_RAX_28[0x56] = 'm';
            extraout_RAX_28[0x57] = 'l';
            extraout_RAX_28[0x58] = '>';
            extraout_RAX_28[0x59] = '\n';
            (c->page).len = 0x5a;
            (c->page).cap = 0x5a;
            puVar8 = extraout_RAX_28;
            pmVar4 = c;
            if (runtime_writeBarrier._0_4_ != 0) {
              puVar8 = (c->page).array;
              runtime_gcWriteBarrier2();
              *extraout_R11_04 = extraout_RAX_29;
              extraout_R11_04[1] = puVar8;
              puVar8 = extraout_RAX_29;
              pmVar4 = extraout_RCX_03;
            }
            (pmVar4->page).array = puVar8;
            iVar7 = (pmVar4->Page).len;
            if (iVar7 != 0) {
              name.len = (int)in_stack_fffffffffffffee8;
              name.str = (uint8 *)in_stack_fffffffffffffee0;
              ~r1.data = in_stack_fffffffffffffef8;
              ~r1.tab = in_stack_fffffffffffffef0;
                    /* Unresolved local var: os.File * f@[???]
                       Unresolved local var: error err@[???] */
              os_OpenFile(name,(int)(pmVar4->Page).str,(io_fs_FileMode)iVar7,(os_File *)0x0,~r1);
              if (extraout_RBX_06 != 0) {
                runtime_mallocgcSmallScanNoHeaderSC2
                          (0x10,(internal_abi_Type *)&DAT_00a95380,true,~r0_08);
                extraout_RAX_36[1] = 0x10;
                *extraout_RAX_36 =
                     "cannot open page/proc/self/statm.native-status-*invalid v4 HELLOinvalid v5 HELLObinary.BigEndiantime: bad [0-9]*0123456789abcdefinvalid duration/etc/resolv.confhostLookupOrder=non-IPv4 addressnon-IPv6 addressunknown network no colon on linehttpcookiemaxnumContent-EncodingUnencryptedHTTP2Already ReportedMultiple ChoicesPayment RequiredUpgrade Requiredinvalid argumentinvalid exchangeobject is remotemessage too longno route to hostremote I/O errorstopped (signal)context canceledinteger overflowdecoratemappingsgcshrinkstackofftracefpunwindoffGC scavenge waitGC worker (idle)page trace flushselect (durable)SIGNONE: no trap__vdso_getrandomheap reservation/gc/gogc:percent, not a functiongc: unswept span KiB work (bg),  mheap.sweepgen=runtime: nelems=workbuf is emptymSpanList.removemSpanList.insertbad special kindpage alloc indexbad summary dataruntime: addr = runtime: base = runtime: head =  already; errno=\nruntime stack:\ninvalid g statusGOTRACEBACK=nonebad g transitionschedule: in cgoreflect mismatch untyped locals missing stackmapbad symbol tablenon-Go function\npointerless type not in ranges:\ngetrandom statessigaction failedno renegotiationSignatureScheme(len out of rangeGo struct field : value of type GODEBUG: value \"2384185791015625invalid bit size0123456789ABCDEFinvalid dns nameRCodeFormatErrorunpacking headerinvalid host: %wProxy-ConnectionWww-AuthenticateContent-Languageapplication/wasmHalfClosedRemoteSETTINGS_TIMEOUTFRAME_SIZE_ERRORinvalid settingssetting_win_sizestream_went_downover_max_streamscontent-encodingallowmultiplevcscryptocustomranddataEnciphermentinvalid key sizeTLSv1.3-SHA2-256TLSv1.2-SHA2-256content-languagecontent-locationwww-authenticateinvalid encodingdivision by zerolength too largeavx512vpclmulqdqpriority_overflownative_send_lanesflow_queue_limitsbulk_target_bytesreflect.Value.IntTime.AppendText: corrupt zip file fractional second0123456789ABCDEFX0123456789abcdefxTransfer-EncodingIf-Modified-Sincemessage too largeunencrypted_http2Moved PermanentlyFailed DependencyToo Many Requestspidfd_send_sign..." /* TRUNCATED STRING LITERAL */
                ;
                ~r0_local.tab = (internal_abi_ITab *)&PTR_DAT_00ad1138;
                runtime_deferreturn();
                return;
              }
              local_38[0] = main___GoConfig__validate_deferwrap1;
              local_a0.fn = local_38;
              local_70 = extraout_RAX_30;
              runtime_deferprocStack(&local_a0);
              runtime_mallocgcSmallScanNoHeaderSC3
                        (0x18,(internal_abi_Type *)&DAT_00aa1c18,true,~r0_09);
              *extraout_RAX_31 = &PTR_DAT_00ad1078;
              puVar5 = extraout_RAX_31;
              if (runtime_writeBarrier._0_4_ != 0) {
                runtime_gcWriteBarrier1();
                *extraout_R11_05 = local_70;
                puVar5 = extraout_RAX_32;
              }
              puVar5[1] = local_70;
              puVar5[2] = 0x40001;
              r.data = in_stack_fffffffffffffee8;
              r.tab = in_stack_fffffffffffffee0;
              ~r0_02.len = (int)in_stack_fffffffffffffef8;
              ~r0_02.array = (uint8 *)in_stack_fffffffffffffef0;
              ~r0_02.cap = (int)in_stack_ffffffffffffff00;
              ~r1_00.data = in_stack_ffffffffffffff10;
              ~r1_00.tab = in_stack_ffffffffffffff08;
              io_ReadAll(r,~r0_02,~r1_00);
              (c->page).len = extraout_RBX_07;
              (c->page).cap = extraout_RCX_04;
              puVar8 = extraout_RAX_33;
              iVar7 = extraout_RBX_07;
              pvVar10 = extraout_RDI_11;
              if (runtime_writeBarrier._0_4_ != 0) {
                runtime_gcWriteBarrier2();
                *extraout_R11_06 = extraout_RAX_34;
                extraout_R11_06[1] = extraout_RSI;
                puVar8 = extraout_RAX_34;
                iVar7 = extraout_RBX_08;
                pvVar10 = extraout_RDI_12;
              }
              (c->page).array = puVar8;
              if ((pvVar10 != (void *)0x0) || (0x40000 < iVar7)) {
                runtime_mallocgcSmallScanNoHeaderSC2
                          (0x10,(internal_abi_Type *)&DAT_00a95380,true,pvVar10);
                extraout_RAX_35[1] = 0x12;
                *extraout_RAX_35 =
                     "page exceeds boundactive_connectionscannot be negativereflect.Value.Uint: day out of rangeTime.MarshalJSON: Time.MarshalText: unknown time zone value out of rangeflag %q contains =flag redefined: %sserver misbehavinginvalid IP address/etc/nsswitch.confinvalid criteria: Proxy-Authenticate404 page not foundconnection refusedTemporary RedirectPermanent RedirectMethod Not AllowedExpectation Failedbad Content-Lengthinput/output errorno child processesfile name too longno locks availableidentifier removedmultihop attemptedRFS specific errorstreams pipe erroroperation canceledsegmentation faultunable to parse IPnetip.ParsePrefix(context.Backgroundadaptivestackstartdontfreezetheworldtraceadvanceperiodtracebackancestorsgarbage collectionsync.RWMutex.RLockGC worker (active)stopping the worldwait until GC endssystem page size (  but memory size /gc/pauses:seconds because dotdotdotruntime: npages = invalid skip valueruntime: range = {runtime: released=index out of rangeruntime:   gp: gp=runtime: getg:  g=forEachP: not done in async preempt\ninstruction bytes:mp.gsignal stack [bad manualFreeListruntime: textAddr  frames elided...\n, locked to thread, synctest bubble bufio: buffer fullunexpected messageexport restrictionat start of stringafter object valuein numeric literalreflect.Value.Elemreflect.Value.Typereflect: Zero(nil)298023223876953125RCodeServerFailureuse of closed fileinvalid character invalid IP-literalapplication/x-gzipFLOW_CONTROL_ERRORframe_goaway_shortUNKNOWN_SETTING_%dconnection is idleunexpected type %Ttrailers_not_endedtrailers_too_large/cpu.cfs_quota_us"
                ;
                ~r0_local.tab = (internal_abi_ITab *)&PTR_DAT_00ad1138;
                runtime_deferreturn();
                return;
              }
            }
            runtime_deferreturn();
            return;
          }
          runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,in_RDI);
          extraout_RAX_37[1] = 0x12;
          *extraout_RAX_37 =
               "invalid shape ratepage exceeds boundactive_connectionscannot be negativereflect.Value.Uint: day out of rangeTime.MarshalJSON: Time.MarshalText: unknown time zone value out of rangeflag %q contains =flag redefined: %sserver misbehavinginvalid IP address/etc/nsswitch.confinvalid criteria: Proxy-Authenticate404 page not foundconnection refusedTemporary RedirectPermanent RedirectMethod Not AllowedExpectation Failedbad Content-Lengthinput/output errorno child processesfile name too longno locks availableidentifier removedmultihop attemptedRFS specific errorstreams pipe erroroperation canceledsegmentation faultunable to parse IPnetip.ParsePrefix(context.Backgroundadaptivestackstartdontfreezetheworldtraceadvanceperiodtracebackancestorsgarbage collectionsync.RWMutex.RLockGC worker (active)stopping the worldwait until GC endssystem page size (  but memory size /gc/pauses:seconds because dotdotdotruntime: npages = invalid skip valueruntime: range = {runtime: released=index out of rangeruntime:   gp: gp=runtime: getg:  g=forEachP: not done in async preempt\ninstruction bytes:mp.gsignal stack [bad manualFreeListruntime: textAddr  frames elided...\n, locked to thread, synctest bubble bufio: buffer fullunexpected messageexport restrictionat start of stringafter object valuein numeric literalreflect.Value.Elemreflect.Value.Typereflect: Zero(nil)298023223876953125RCodeServerFailureuse of closed fileinvalid character invalid IP-literalapplication/x-gzipFLOW_CONTROL_ERRORframe_goaway_shortUNKNOWN_SETTING_%dconnection is idleunexpected type %Ttrailers_not_endedtrailers_too_large/cpu.cfs_quota_us"
          ;
          ~r0_local.tab = (internal_abi_ITab *)&PTR_DAT_00ad1138;
          runtime_deferreturn();
          return;
        }
        puVar8 = *ppuVar9;
        s_00.len = (int)in_stack_fffffffffffffee8;
        s_00.str = (uint8 *)in_stack_fffffffffffffee0;
        ~r0_00._8_8_ = in_stack_fffffffffffffef8;
        ~r0_00._0_8_ = in_stack_fffffffffffffef0;
                    /* Unresolved local var: bool valid@[???] */
        net_parseIP(s_00,~r0_00,SUB81(puVar8,0));
        if (extraout_AL == '\0') {
          puVar3 = (uint8 *)0x0;
        }
        else {
          puVar3 = addr;
        }
        pvVar10 = extraout_RDI_03;
        if (puVar3 == (uint8 *)0x0) goto LAB_006e07cc;
        s_01.len = (int)in_stack_fffffffffffffee8;
        s_01.str = (uint8 *)in_stack_fffffffffffffee0;
        ~r0_01._8_8_ = in_stack_fffffffffffffef8;
        ~r0_01._0_8_ = in_stack_fffffffffffffef0;
                    /* Unresolved local var: bool valid@[???] */
        net_parseIP(s_01,~r0_01,SUB81(puVar8,0));
        addr_1._0_8_ = in_stack_fffffffffffffee0;
        addr_1._8_8_ = in_stack_fffffffffffffee8;
        if (extraout_AL_00 == '\0') {
          iVar12 = 0;
          puVar8 = (uint8 *)0x0;
        }
        else {
          iVar12 = 0x10;
          puVar8 = addr_1;
        }
        if (iVar12 != 4) {
          if (iVar12 == 0x10) {
                    /* Unresolved local var: int i@[???] */
            for (iVar12 = 0; iVar12 < 10; iVar12 = iVar12 + 1) {
              if (puVar8[iVar12] != 0) goto LAB_006dfe85;
            }
            if ((puVar8[10] == 0xff) && (puVar8[0xb] == 0xff)) {
              puVar8 = puVar8 + 0xc;
              goto LAB_006dfe87;
            }
          }
LAB_006dfe85:
          puVar8 = (uint8 *)0x0;
        }
LAB_006dfe87:
        pvVar10 = extraout_RDI_04;
        if (puVar8 == (uint8 *)0x0) {
LAB_006e07cc:
          runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,pvVar10)
          ;
          extraout_RAX_41[1] = 0x13;
          *extraout_RAX_41 = &DAT_00760288;
          ~r0_local.tab = (internal_abi_ITab *)&PTR_DAT_00ad1138;
          runtime_deferreturn();
          return;
        }
        ppuVar9 = ppuVar9 + 2;
        iVar7 = iVar7 + 1;
        pmVar4 = c;
        in_RDI = extraout_RDI_04;
      } while( true );
    }
  }
  runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,in_RDI);
  extraout_RAX_12[1] = 0x22;
  *extraout_RAX_12 =
       "certificate paths must be absolute: day-of-year does not match monthflag provided but not defined: -%shttp: connection has been hijackedhttp: invalid Content-Length of %qBaseContext returned a nil contexttoo many references: cannot spliceslice bounds out of range [:%x:%y]slice bounds out of range [%x:%y:]SIGURG: urgent condition on socketruntime: standard file descriptor out of memory allocating allArenas... too many potential issues ...\n/gc/finalizers/executed:finalizers/memory/classes/heap/objects:bytesruntime.SetFinalizer: cannot pass attempt to drain too many elementsspmc capacity must be a power of 2too many pages allocated in chunk?mspan.ensureSwept: m is not lockedruntime: netpollBreak write failedforEachP: sched.safePointWait != 0schedule: spinning with local workentersyscallblock inconsistent bp entersyscallblock inconsistent sp runtime: g is running but p is notinvalid timer channel: no capacityexpected an RSA public key, got %Tconnection doesn\'t support Ed25519tls: malformed key_share extensionTLS 1.3, server CertificateVerify"
  ;
  ~r0_local.tab = (internal_abi_ITab *)&PTR_DAT_00ad1138;
  runtime_deferreturn();
  return;
}

