// rea decompile_all
// name: main.(*Endpoint).UnmarshalJSON
// address: 0x6de520
// body: available
// range: 0x6de520-0x6de748 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


void main___Endpoint__UnmarshalJSON(main_Endpoint *e,__uint8 b,error ~r0)

{
  undefined8 extraout_RAX;
  int extraout_RAX_00;
  undefined8 *extraout_RAX_01;
  int extraout_RAX_02;
  int extraout_RAX_03;
  undefined8 *extraout_RAX_04;
  main_Endpoint *extraout_RAX_05;
  undefined8 in_RCX;
  undefined8 extraout_RCX;
  undefined8 in_RBX;
  undefined8 extraout_RBX;
  undefined1 *unaff_RBP;
  undefined1 *puVar1;
  void *in_RDI;
  void *~r0_00;
  void *extraout_RDI;
  void *extraout_RDI_00;
  void *~r0_01;
  void *extraout_RDI_01;
  int unaff_R14;
  bool bVar2;
  
  do {
                    /* Unresolved local var: []encoding/json/jsontext.Value * &parts@[???] */
    puVar1 = unaff_RBP;
    if (*(undefined1 **)(unaff_R14 + 0x10) < register0x00000020) {
      puVar1 = (undefined1 *)((int)register0x00000020 + -8);
      *(undefined1 **)((int)register0x00000020 + -8) = unaff_RBP;
      *(main_Endpoint **)((int)register0x00000020 + 8) = e;
      *(undefined8 *)((int)register0x00000020 + 0x18) = in_RCX;
      *(undefined8 *)((int)register0x00000020 + 0x10) = in_RBX;
      *(void **)((int)register0x00000020 + 0x20) = in_RDI;
      *(undefined8 *)((int)register0x00000020 + -0x68) = 0x6de55f;
      runtime_mallocgcSmallScanNoHeaderSC3(0x18,(internal_abi_Type *)&DAT_00a61cb8,true,in_RDI);
      *(undefined8 *)((int)register0x00000020 + -0x10) = extraout_RAX;
      *(undefined ***)((int)register0x00000020 + -0x20) = &PTR_DAT_00ad1178;
      *(encoding_json_internal_jsonopts_Struct **)((int)register0x00000020 + -0x18) =
           &encoding_json_internal_jsonopts_DefaultOptionsV1;
      *(undefined8 *)((int)register0x00000020 + -0x68) = 0x6de5ab;
      encoding_json_v2_Unmarshal
                (*(__uint8 *)((int)register0x00000020 + -0x60),
                 *(interface___ *)((int)register0x00000020 + -0x48),
                 *(__encoding_json_internal_jsonopts_Options *)((int)register0x00000020 + -0x38),
                 *(error *)((int)register0x00000020 + -0x20));
      if ((extraout_RAX_00 != 0) || (*(int *)(*(int *)((int)register0x00000020 + -0x10) + 8) != 2))
      {
        *(undefined8 *)((int)register0x00000020 + -0x68) = 0x6de5d2;
        runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,~r0_00);
        extraout_RAX_01[1] = 0x1d;
        *extraout_RAX_01 = &DAT_007658b6;
        return;
      }
      *(undefined ***)((int)register0x00000020 + -0x20) = &PTR_DAT_00ad1178;
      *(encoding_json_internal_jsonopts_Struct **)((int)register0x00000020 + -0x18) =
           &encoding_json_internal_jsonopts_DefaultOptionsV1;
      *(undefined8 *)((int)register0x00000020 + -0x68) = 0x6de63b;
      encoding_json_v2_Unmarshal
                (*(__uint8 *)((int)register0x00000020 + -0x60),
                 *(interface___ *)((int)register0x00000020 + -0x48),
                 *(__encoding_json_internal_jsonopts_Options *)((int)register0x00000020 + -0x38),
                 *(error *)((int)register0x00000020 + -0x20));
      if (extraout_RAX_02 != 0) {
        bVar2 = true;
        ~r0_01 = extraout_RDI;
        goto LAB_006de6af;
      }
      if (1 < *(uint *)(*(int *)((int)register0x00000020 + -0x10) + 8)) {
        *(undefined ***)((int)register0x00000020 + -0x20) = &PTR_DAT_00ad1178;
        *(encoding_json_internal_jsonopts_Struct **)((int)register0x00000020 + -0x18) =
             &encoding_json_internal_jsonopts_DefaultOptionsV1;
        *(undefined8 *)((int)register0x00000020 + -0x68) = 0x6de6a9;
        encoding_json_v2_Unmarshal
                  (*(__uint8 *)((int)register0x00000020 + -0x60),
                   *(interface___ *)((int)register0x00000020 + -0x48),
                   *(__encoding_json_internal_jsonopts_Options *)((int)register0x00000020 + -0x38),
                   *(error *)((int)register0x00000020 + -0x20));
        bVar2 = extraout_RAX_03 != 0;
        ~r0_01 = extraout_RDI_00;
LAB_006de6af:
        if (((bVar2) || (*(int *)(*(int *)((int)register0x00000020 + 8) + 8) == 0)) ||
           (0xfffe < *(int *)(*(int *)((int)register0x00000020 + 8) + 0x10) - 1U)) {
          *(undefined8 *)((int)register0x00000020 + -0x68) = 0x6de6e5;
          runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,~r0_01);
          extraout_RAX_04[1] = 0x10;
          *extraout_RAX_04 =
               "invalid endpointinvalid listenercannot open page/proc/self/statm.native-status-*invalid v4 HELLOinvalid v5 HELLObinary.BigEndiantime: bad [0-9]*0123456789abcdefinvalid duration/etc/resolv.confhostLookupOrder=non-IPv4 addressnon-IPv6 addressunknown network no colon on linehttpcookiemaxnumContent-EncodingUnencryptedHTTP2Already ReportedMultiple ChoicesPayment RequiredUpgrade Requiredinvalid argumentinvalid exchangeobject is remotemessage too longno route to hostremote I/O errorstopped (signal)context canceledinteger overflowdecoratemappingsgcshrinkstackofftracefpunwindoffGC scavenge waitGC worker (idle)page trace flushselect (durable)SIGNONE: no trap__vdso_getrandomheap reservation/gc/gogc:percent, not a functiongc: unswept span KiB work (bg),  mheap.sweepgen=runtime: nelems=workbuf is emptymSpanList.removemSpanList.insertbad special kindpage alloc indexbad summary dataruntime: addr = runtime: base = runtime: head =  already; errno=\nruntime stack:\ninvalid g statusGOTRACEBACK=nonebad g transitionschedule: in cgoreflect mismatch untyped locals missing stackmapbad symbol tablenon-Go function\npointerless type not in ranges:\ngetrandom statessigaction failedno renegotiationSignatureScheme(len out of rangeGo struct field : value of type GODEBUG: value \"2384185791015625invalid bit size0123456789ABCDEFinvalid dns nameRCodeFormatErrorunpacking headerinvalid host: %wProxy-ConnectionWww-AuthenticateContent-Languageapplication/wasmHalfClosedRemoteSETTINGS_TIMEOUTFRAME_SIZE_ERRORinvalid settingssetting_win_sizestream_went_downover_max_streamscontent-encodingallowmultiplevcscryptocustomranddataEnciphermentinvalid key sizeTLSv1.3-SHA2-256TLSv1.2-SHA2-256content-languagecontent-locationwww-authenticateinvalid encodingdivision by zerolength too largeavx512vpclmulqdqpriority_overflownative_send_lanesflow_queue_limitsbulk_target_bytesreflect.Value.IntTime.AppendText: corrupt zip file fractional second0123456789ABCDEFX0123456789abcdefxTransfer-EncodingIf-Modified-Sincemessage too largeunencrypted_http2Moved PermanentlyFailed Dependency..." /* TRUNCATED STRING LITERAL */
          ;
          return;
        }
        return;
      }
      *(undefined8 *)((int)register0x00000020 + -0x68) = 0x6de716;
      runtime_panicBounds();
      register0x00000020 = (BADSPACEBASE *)((int)register0x00000020 + -0x60);
      e = extraout_RAX_05;
      in_RCX = extraout_RCX;
      in_RBX = extraout_RBX;
      in_RDI = extraout_RDI_01;
    }
    *(main_Endpoint **)((int)register0x00000020 + 8) = e;
    *(undefined8 *)((int)register0x00000020 + 0x10) = in_RBX;
    *(undefined8 *)((int)register0x00000020 + 0x18) = in_RCX;
    *(void **)((int)register0x00000020 + 0x20) = in_RDI;
    *(undefined8 *)((int)register0x00000020 + -8) = 0x6de730;
    runtime_morestack_noctxt();
    e = *(main_Endpoint **)((int)register0x00000020 + 8);
    in_RBX = *(undefined8 *)((int)register0x00000020 + 0x10);
    in_RCX = *(undefined8 *)((int)register0x00000020 + 0x18);
    in_RDI = *(void **)((int)register0x00000020 + 0x20);
    unaff_RBP = puVar1;
  } while( true );
}

